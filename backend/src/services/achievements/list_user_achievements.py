from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Any, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from const.achievements import rarity_tier_for_percent
from models.achievement import Achievement, AchievementKind
from models.collection import Collection
from models.user_achievement import UserAchievement
from models.user_achievement_pin import UserAchievementPin
from models.user_collection_progress import UserCollectionProgress
from services.achievements.metrics import AchievementMetrics, ComputeAchievementMetricsService


@dataclass(frozen=True, slots=True)
class UserAchievementItemDTO:
    slug: str
    kind: AchievementKind
    family_slug: str | None
    tier: int | None
    title: str
    description: str | None
    icon_key: str | None
    collection_slug: str | None
    target_value: int | None
    progress_current: int | None
    progress_target: int | None
    progress_percent: float | None
    unlocked: bool
    unlocked_at: dt.datetime | None
    unlock_context: dict[str, Any] | None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None
    rarity_tier: str | None
    rarity_calculated_at: dt.datetime | None
    is_pinned: bool
    pin_slot_index: int | None
    sort_order: int


def _progress_percent(current: int | None, target: int | None) -> float | None:
    if current is None or target is None or target <= 0:
        return None
    return round(min(current / target, 1.0) * 100.0, 2)


@dataclass
class ListUserAchievementsService:
    """Return catalog achievements merged with unlock, progress, rarity, and pin state."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID) -> list[UserAchievementItemDTO]:
        achievements = list(
            (
                await self._session.execute(
                    select(Achievement).order_by(Achievement.sort_order, Achievement.slug)
                )
            )
            .scalars()
            .all()
        )
        if not achievements:
            return []

        achievement_ids = [int(a.id) for a in achievements]
        unlocked_rows = (
            (
                await self._session.execute(
                    select(UserAchievement).where(
                        UserAchievement.user_id == user_id,
                        UserAchievement.achievement_id.in_(achievement_ids),
                    )
                )
            )
            .scalars()
            .all()
        )
        unlocked_by_id = {int(row.achievement_id): row for row in unlocked_rows}

        pin_rows = (
            (
                await self._session.execute(
                    select(UserAchievementPin).where(
                        UserAchievementPin.user_id == user_id,
                        UserAchievementPin.achievement_id.in_(achievement_ids),
                    )
                )
            )
            .scalars()
            .all()
        )
        pin_by_achievement_id = {int(row.achievement_id): int(row.slot_index) for row in pin_rows}

        metrics = await ComputeAchievementMetricsService.build(self._session).execute(user_id)
        collection_progress = await self._load_collection_progress(user_id)

        return [
            self._build_item(
                achievement,
                metrics=metrics,
                collection_progress=collection_progress,
                unlocked=unlocked_by_id.get(int(achievement.id)),
                pin_slot=pin_by_achievement_id.get(int(achievement.id)),
            )
            for achievement in achievements
        ]

    def _build_item(
        self,
        achievement: Achievement,
        *,
        metrics: AchievementMetrics,
        collection_progress: dict[str, tuple[int, int]],
        unlocked: UserAchievement | None,
        pin_slot: int | None,
    ) -> UserAchievementItemDTO:
        current, target = self._progress_values(
            achievement,
            metrics=metrics,
            collection_progress=collection_progress,
        )
        rarity_percent = (
            float(achievement.rarity_percent) if achievement.rarity_percent is not None else None
        )
        return UserAchievementItemDTO(
            slug=achievement.slug,
            kind=achievement.kind,
            family_slug=achievement.family_slug,
            tier=achievement.tier,
            title=achievement.title,
            description=achievement.description,
            icon_key=achievement.icon_key,
            collection_slug=achievement.collection_slug,
            target_value=achievement.target_value,
            progress_current=current,
            progress_target=target,
            progress_percent=_progress_percent(current, target),
            unlocked=unlocked is not None,
            unlocked_at=unlocked.unlocked_at if unlocked is not None else None,
            unlock_context=unlocked.unlock_context if unlocked is not None else None,
            holders_count=int(achievement.holders_count),
            eligible_users_count=int(achievement.eligible_users_count),
            rarity_percent=rarity_percent,
            rarity_tier=rarity_tier_for_percent(rarity_percent),
            rarity_calculated_at=achievement.rarity_calculated_at,
            is_pinned=pin_slot is not None,
            pin_slot_index=pin_slot,
            sort_order=int(achievement.sort_order),
        )

    def _progress_values(
        self,
        achievement: Achievement,
        *,
        metrics: AchievementMetrics,
        collection_progress: dict[str, tuple[int, int]],
    ) -> tuple[int | None, int | None]:
        if achievement.kind == AchievementKind.collection:
            slug = achievement.collection_slug
            if slug is None:
                return None, None
            rated, total = collection_progress.get(slug, (0, 0))
            return rated, total

        metric = achievement.progress_metric
        target = achievement.target_value
        if metric is None or target is None:
            return None, None
        return metrics.value_for(metric), target

    async def _load_collection_progress(self, user_id: UUID) -> dict[str, tuple[int, int]]:
        rows = (
            await self._session.execute(
                select(
                    Collection.slug,
                    UserCollectionProgress.rated_count,
                    UserCollectionProgress.total_count,
                )
                .join(
                    UserCollectionProgress,
                    UserCollectionProgress.collection_id == Collection.id,
                )
                .where(UserCollectionProgress.user_id == user_id)
            )
        ).all()
        return {str(slug): (int(rated), int(total)) for slug, rated, total in rows}
