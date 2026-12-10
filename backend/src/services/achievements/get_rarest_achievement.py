from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Any, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from const.achievements import rarity_tier_for_percent
from models.achievement import Achievement, AchievementKind
from models.user_achievement import UserAchievement


@dataclass(frozen=True, slots=True)
class RarestAchievementDTO:
    slug: str
    kind: AchievementKind
    family_slug: str | None
    tier: int | None
    title: str
    description: str | None
    icon_key: str | None
    collection_slug: str | None
    unlocked_at: dt.datetime
    unlock_context: dict[str, Any] | None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None
    rarity_tier: str | None
    rarity_calculated_at: dt.datetime | None


@dataclass
class GetRarestAchievementService:
    """Return the user's unlocked achievement with the lowest holder share."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID) -> RarestAchievementDTO | None:
        row = (
            await self._session.execute(
                select(UserAchievement, Achievement)
                .join(Achievement, Achievement.id == UserAchievement.achievement_id)
                .where(
                    UserAchievement.user_id == user_id,
                    Achievement.rarity_percent.is_not(None),
                )
                .order_by(
                    Achievement.rarity_percent.asc(),
                    UserAchievement.unlocked_at.desc(),
                )
                .limit(1)
            )
        ).one_or_none()
        if row is None:
            return None
        user_achievement, achievement = row
        rarity_percent = (
            float(achievement.rarity_percent) if achievement.rarity_percent is not None else None
        )
        return RarestAchievementDTO(
            slug=achievement.slug,
            kind=achievement.kind,
            family_slug=achievement.family_slug,
            tier=achievement.tier,
            title=achievement.title,
            description=achievement.description,
            icon_key=achievement.icon_key,
            collection_slug=achievement.collection_slug,
            unlocked_at=user_achievement.unlocked_at,
            unlock_context=user_achievement.unlock_context,
            holders_count=int(achievement.holders_count),
            eligible_users_count=int(achievement.eligible_users_count),
            rarity_percent=rarity_percent,
            rarity_tier=rarity_tier_for_percent(rarity_percent),
            rarity_calculated_at=achievement.rarity_calculated_at,
        )
