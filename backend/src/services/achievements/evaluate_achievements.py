"""Single entry point for achievement unlocks.

Every unlock path (card create/update/delete, collection completion) goes through
``EvaluateAchievementsService`` so the unlock rule lives in exactly one place.
"""

from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Any, Literal, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.dialects.postgresql import insert as pg_insert
from sqlalchemy.ext.asyncio import AsyncSession

from models.achievement import Achievement, AchievementKind
from models.collection import Collection
from models.user_achievement import UserAchievement
from models.user_collection_progress import UserCollectionProgress
from services.achievements.metrics import AchievementMetrics, ComputeAchievementMetricsService

UnlockTrigger = Literal['card_created', 'card_updated', 'card_deleted', 'collection_completed']


@dataclass(frozen=True, slots=True)
class UnlockedAchievement:
    slug: str
    kind: AchievementKind
    title: str
    description: str | None
    icon_key: str | None
    tier: int | None
    family_slug: str | None
    target_value: int | None
    unlock_context: dict[str, Any] | None
    unlocked_at: dt.datetime


@dataclass
class EvaluateAchievementsService:
    """Unlock every catalog achievement whose target the user has reached.

    Idempotent: already-unlocked rows are skipped, so calling it on every card mutation is safe.
    Never deletes rows — unlocks are sticky.
    """

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self,
        user_id: UUID,
        *,
        trigger: UnlockTrigger = 'card_created',
    ) -> list[UnlockedAchievement]:
        _ = trigger  # kept for call-site readability and future per-trigger tuning
        achievements = list((await self._session.execute(select(Achievement))).scalars().all())
        if not achievements:
            return []

        unlocked_ids = set(
            (
                await self._session.execute(
                    select(UserAchievement.achievement_id).where(UserAchievement.user_id == user_id)
                )
            )
            .scalars()
            .all()
        )

        candidates = [a for a in achievements if int(a.id) not in unlocked_ids]
        if not candidates:
            return []

        metrics = await ComputeAchievementMetricsService.build(self._session).execute(user_id)
        collection_progress = await self._load_collection_progress(user_id)

        newly_unlocked: list[UnlockedAchievement] = []
        now = dt.datetime.now(dt.UTC)
        for achievement in candidates:
            reached, context = self._is_reached(
                achievement,
                metrics=metrics,
                collection_progress=collection_progress,
            )
            if not reached:
                continue
            stmt = (
                pg_insert(UserAchievement)
                .values(
                    user_id=user_id,
                    achievement_id=int(achievement.id),
                    unlocked_at=now,
                    unlock_context=context,
                )
                .on_conflict_do_nothing(index_elements=['user_id', 'achievement_id'])
            )
            result = await self._session.execute(stmt)
            if result.rowcount == 0:
                continue
            newly_unlocked.append(
                UnlockedAchievement(
                    slug=achievement.slug,
                    kind=achievement.kind,
                    title=achievement.title,
                    description=achievement.description,
                    icon_key=achievement.icon_key,
                    tier=achievement.tier,
                    family_slug=achievement.family_slug,
                    target_value=achievement.target_value,
                    unlock_context=context,
                    unlocked_at=now,
                )
            )

        if newly_unlocked:
            await self._session.commit()
        return newly_unlocked

    def _is_reached(
        self,
        achievement: Achievement,
        *,
        metrics: AchievementMetrics,
        collection_progress: dict[str, tuple[int, int]],
    ) -> tuple[bool, dict[str, Any] | None]:
        if achievement.kind == AchievementKind.collection:
            slug = achievement.collection_slug
            if slug is None:
                return False, None
            rated, total = collection_progress.get(slug, (0, 0))
            return total > 0 and rated >= total, None

        metric = achievement.progress_metric
        target = achievement.target_value
        if metric is None or target is None:
            return False, None

        if metric == 'director_marathon_count':
            marathon = metrics.director_marathon
            return marathon.count >= target, dict(marathon.context or {})
        if metric == 'franchise_marathon_count':
            marathon = metrics.franchise_marathon
            return marathon.count >= target, dict(marathon.context or {})

        return metrics.value_for(metric) >= target, None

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
