"""Валидация «поделиться карточкой» — адресаты должны существовать в ``user``."""

from __future__ import annotations

from dataclasses import dataclass
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User
from models.user_card import UserCard


@dataclass(frozen=True, slots=True)
class ShareUserCardOutcome:
    recipient_ids: tuple[UUID, ...]


class UserCardNotFoundForShareError(Exception):
    pass


class ShareUserCardForbiddenError(Exception):
    pass


class ShareRecipientsEmptyError(Exception):
    pass


class ShareRecipientsTooManyError(Exception):
    pass


class ShareRecipientsNotFollowersError(Exception):
    pass


_MAX_RECIPIENTS = 100


class ShareUserCardService:
    """Проверяет владельца карточки и что все адресаты существуют (не автор)."""

    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def execute(
        self,
        actor_user_id: UUID,
        card_id: int,
        recipient_user_ids: list[UUID],
    ) -> ShareUserCardOutcome:
        unique = tuple(dict.fromkeys(recipient_user_ids))
        if len(unique) == 0:
            raise ShareRecipientsEmptyError
        if len(unique) > _MAX_RECIPIENTS:
            raise ShareRecipientsTooManyError

        card = await self._session.get(UserCard, card_id)
        if card is None:
            raise UserCardNotFoundForShareError()
        if card.user_id != actor_user_id:
            raise ShareUserCardForbiddenError()

        if actor_user_id in unique:
            raise ShareRecipientsNotFollowersError()

        stmt = select(User.id).where(User.id.in_(unique))
        rows = (await self._session.execute(stmt)).scalars().all()
        found = set(rows)
        if len(found) != len(unique):
            raise ShareRecipientsNotFollowersError()

        return ShareUserCardOutcome(recipient_ids=unique)
