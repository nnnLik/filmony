from __future__ import annotations

import datetime as dt
from collections.abc import Sequence
from dataclasses import dataclass
from math import isfinite
from uuid import UUID

from sqlalchemy import delete, select
from sqlalchemy.ext.asyncio import AsyncSession

from models.card_enums import CardCompany, CardMoodAfter, CardMoodBefore
from models.card_tag import CardTag
from models.reaction_type import ReactionType
from models.user_card import UserCard
from services.achievements.evaluate_achievements import (
    EvaluateAchievementsService,
    UnlockedAchievement,
)
from services.collections.refresh_progress_for_film import RefreshProgressForFilmService
from services.text.reaction_shortcodes import (
    LEGACY_ASCII_REACTION_RE,
    LEGACY_UNICODE_REACTION_RE,
    SHORTCODE_TOKEN_RE,
    UnknownReactionTokenError,
    rewrite_reaction_tokens,
)
from services.text.spoiler_tokens import (
    SpoilerTokenValidationError,
    validate_spoiler_tokens,
)
from services.user_card_categories.resolve_user_card_category_id_for_owner import (
    ResolveUserCardCategoryIdForOwnerService,
)


class UserCardNotFoundError(Exception):
    pass


class UserCardForbiddenError(Exception):
    pass


class UserCardValidationError(Exception):
    pass


@dataclass(frozen=True, slots=True)
class UpdateUserCardInput:
    rating: float | None = None
    company: CardCompany | None = None
    mood_before: CardMoodBefore | None = None
    mood_after: CardMoodAfter | None = None
    custom_tags: Sequence[str] | None = None
    watch_note: str | None = None
    is_favorite: bool | None = None
    category_id: int | None = None


def _normalize_rating(value: float) -> float:
    if not isfinite(value):
        raise UserCardValidationError('rating must be finite')
    snapped = round(value * 2) / 2
    if abs(snapped - value) > 1e-8:
        raise UserCardValidationError('rating must have 0.5 step')
    if snapped < 1 or snapped > 10:
        raise UserCardValidationError('rating must be in [1, 10]')
    return snapped


def _watch_note_may_contain_reaction_tokens(text: str) -> bool:
    return (
        SHORTCODE_TOKEN_RE.search(text) is not None
        or LEGACY_UNICODE_REACTION_RE.search(text) is not None
        or LEGACY_ASCII_REACTION_RE.search(text) is not None
    )


async def _normalize_watch_note(session: AsyncSession, raw: str) -> str:
    s = raw.strip()
    try:
        if _watch_note_may_contain_reaction_tokens(s):
            rows = (await session.execute(select(ReactionType.id, ReactionType.shortcode))).all()
            id_to_shortcode = {int(rid): str(code) for rid, code in rows}
            s = rewrite_reaction_tokens(
                s,
                id_to_shortcode=id_to_shortcode,
                known_shortcodes=set(id_to_shortcode.values()),
            )
        return validate_spoiler_tokens(s)
    except (SpoilerTokenValidationError, UnknownReactionTokenError) as e:
        raise UserCardValidationError(str(e)) from e


def _normalize_tags(tags: Sequence[str]) -> list[str]:
    normalized: list[str] = []
    seen: set[str] = set()
    for raw in tags:
        tag = raw.strip()
        if tag == '':
            continue
        if len(tag) > 40:
            raise UserCardValidationError('custom tag max length is 40')
        key = tag.lower()
        if key in seen:
            continue
        seen.add(key)
        normalized.append(tag)
    if len(normalized) > 5:
        raise UserCardValidationError('max 5 custom tags allowed')
    return normalized


class UpdateUserCardService:
    def __init__(self, session: AsyncSession) -> None:
        self._session = session
        self._newly_unlocked: list[UnlockedAchievement] = []

    @property
    def newly_unlocked_achievements(self) -> list[UnlockedAchievement]:
        """Achievements unlocked by the most recent ``execute`` call (empty when none)."""
        return list(self._newly_unlocked)

    async def execute(
        self, card_id: int, viewer_user_id: UUID, payload: UpdateUserCardInput
    ) -> UserCard:
        card = (
            await self._session.execute(select(UserCard).where(UserCard.id == card_id))
        ).scalar_one_or_none()
        if card is None:
            raise UserCardNotFoundError
        if card.user_id != viewer_user_id:
            raise UserCardForbiddenError
        if (
            payload.rating is None
            and payload.company is None
            and payload.mood_before is None
            and payload.mood_after is None
            and payload.custom_tags is None
            and payload.watch_note is None
            and payload.is_favorite is None
            and payload.category_id is None
        ):
            raise UserCardValidationError('at least one field must be provided')

        if card.is_planned and (
            payload.rating is not None
            or payload.mood_before is not None
            or payload.mood_after is not None
            or payload.custom_tags is not None
            or payload.is_favorite is not None
        ):
            raise UserCardValidationError(
                'cannot update rating, mood, tags, or favorite on planned cards'
            )

        if payload.category_id is not None:
            try:
                card.category_id = await ResolveUserCardCategoryIdForOwnerService.build(
                    self._session
                ).execute(viewer_user_id, payload.category_id)
            except ResolveUserCardCategoryIdForOwnerService.CategoryNotFoundForUserError as e:
                raise UserCardValidationError('category not found') from e

        if payload.is_favorite is not None:
            if payload.is_favorite:
                card.is_favorite = True
                card.favorite_marked_at = dt.datetime.now(dt.UTC)
            else:
                card.is_favorite = False
                card.favorite_marked_at = None

        if payload.rating is not None:
            card.rating = _normalize_rating(payload.rating)
        if payload.company is not None:
            card.company = payload.company.value
        if payload.mood_before is not None:
            card.mood_before = payload.mood_before.value
        if payload.mood_after is not None:
            card.mood_after = payload.mood_after.value

        if payload.custom_tags is not None:
            tags = _normalize_tags(payload.custom_tags)
            await self._session.execute(delete(CardTag).where(CardTag.card_id == card.id))
            if tags:
                self._session.add_all([CardTag(card_id=card.id, tag=tag) for tag in tags])

        if payload.watch_note is not None:
            card.watch_note = await _normalize_watch_note(self._session, payload.watch_note)

        await self._session.commit()
        await self._session.refresh(card)
        if card.film_id is not None:
            await RefreshProgressForFilmService.build(self._session).execute(
                viewer_user_id,
                card.film_id,
                unlock_achievements=False,
            )
        self._newly_unlocked = await EvaluateAchievementsService.build(self._session).execute(
            viewer_user_id,
            trigger='card_updated',
        )
        return card
