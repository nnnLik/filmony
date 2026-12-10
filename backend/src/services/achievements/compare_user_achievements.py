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
class ComparedAchievementDTO:
    slug: str
    kind: AchievementKind
    title: str
    description: str | None
    icon_key: str | None
    unlocked_at: dt.datetime
    unlock_context: dict[str, Any] | None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None
    rarity_tier: str | None


@dataclass(frozen=True, slots=True)
class AchievementComparisonDTO:
    shared: list[ComparedAchievementDTO]
    only_viewer: list[ComparedAchievementDTO]
    only_target: list[ComparedAchievementDTO]


def _to_dto(achievement: Achievement, user_achievement: UserAchievement) -> ComparedAchievementDTO:
    rarity_percent = (
        float(achievement.rarity_percent) if achievement.rarity_percent is not None else None
    )
    return ComparedAchievementDTO(
        slug=achievement.slug,
        kind=achievement.kind,
        title=achievement.title,
        description=achievement.description,
        icon_key=achievement.icon_key,
        unlocked_at=user_achievement.unlocked_at,
        unlock_context=user_achievement.unlock_context,
        holders_count=int(achievement.holders_count),
        eligible_users_count=int(achievement.eligible_users_count),
        rarity_percent=rarity_percent,
        rarity_tier=rarity_tier_for_percent(rarity_percent),
    )


@dataclass
class CompareUserAchievementsService:
    """Diff unlocked achievements between the viewer and another user."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self,
        *,
        viewer_user_id: UUID,
        target_user_id: UUID,
    ) -> AchievementComparisonDTO:
        viewer = await self._load(viewer_user_id)
        target = await self._load(target_user_id)

        shared: list[ComparedAchievementDTO] = []
        only_viewer: list[ComparedAchievementDTO] = []
        only_target: list[ComparedAchievementDTO] = []
        for slug, dto in viewer.items():
            if slug in target:
                shared.append(dto)
            else:
                only_viewer.append(dto)
        for slug, dto in target.items():
            if slug not in viewer:
                only_target.append(dto)

        def _sort(items: list[ComparedAchievementDTO]) -> list[ComparedAchievementDTO]:
            return sorted(
                items, key=lambda item: (item.rarity_percent is None, item.rarity_percent or 0.0)
            )

        return AchievementComparisonDTO(
            shared=_sort(shared),
            only_viewer=_sort(only_viewer),
            only_target=_sort(only_target),
        )

    async def _load(self, user_id: UUID) -> dict[str, ComparedAchievementDTO]:
        rows = (
            await self._session.execute(
                select(UserAchievement, Achievement)
                .join(Achievement, Achievement.id == UserAchievement.achievement_id)
                .where(UserAchievement.user_id == user_id)
            )
        ).all()
        return {
            achievement.slug: _to_dto(achievement, user_achievement)
            for user_achievement, achievement in rows
        }
