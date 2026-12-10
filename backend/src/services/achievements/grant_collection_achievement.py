from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from services.achievements.evaluate_achievements import (
    EvaluateAchievementsService,
    UnlockedAchievement,
)


@dataclass
class GrantCollectionAchievementService:
    """Thin adapter kept for the collection completion hook.

    Delegates to ``EvaluateAchievementsService`` so collection unlocks share the single unlock
    path with milestone and marathon achievements. Idempotent and sticky.
    """

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID, collection_slug: str) -> list[UnlockedAchievement]:
        _ = collection_slug  # evaluation covers every catalog achievement, including this one
        return await EvaluateAchievementsService.build(self._session).execute(
            user_id,
            trigger='collection_completed',
        )
