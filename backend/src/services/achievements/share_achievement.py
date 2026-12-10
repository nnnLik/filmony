from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.achievement import Achievement
from models.feed_post import FeedPost
from models.user_achievement import UserAchievement

SHARE_DEDUPE_WINDOW = dt.timedelta(hours=24)


@dataclass
class ShareAchievementService:
    """Create a feed post announcing an unlocked achievement (user-initiated)."""

    _session: AsyncSession

    class AchievementNotFound(Exception):
        pass

    class AchievementNotUnlocked(Exception):
        pass

    class AlreadyShared(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, *, user_id: UUID, achievement_slug: str) -> FeedPost:
        achievement = (
            await self._session.execute(
                select(Achievement).where(Achievement.slug == achievement_slug)
            )
        ).scalar_one_or_none()
        if achievement is None:
            raise self.AchievementNotFound

        unlocked = (
            await self._session.execute(
                select(UserAchievement).where(
                    UserAchievement.user_id == user_id,
                    UserAchievement.achievement_id == int(achievement.id),
                )
            )
        ).scalar_one_or_none()
        if unlocked is None:
            raise self.AchievementNotUnlocked

        # ``FeedPost.created_at`` is stored naive UTC (see ``CreatedAtMixin``).
        since = dt.datetime.now(dt.UTC).replace(tzinfo=None) - SHARE_DEDUPE_WINDOW
        recent = (
            await self._session.execute(
                select(FeedPost.id).where(
                    FeedPost.user_id == user_id,
                    FeedPost.achievement_id == int(achievement.id),
                    FeedPost.created_at >= since,
                )
            )
        ).first()
        if recent is not None:
            raise self.AlreadyShared

        rarity = (
            f'Её получили {float(achievement.rarity_percent):.1f}% пользователей. '
            if achievement.rarity_percent is not None
            else ''
        )
        body = f'🏆 Получил ачивку «{achievement.title}». {rarity}'.strip()

        post = FeedPost(
            user_id=user_id,
            body=body,
            image_url=None,
            referenced_card_id=None,
            source_comment_id=None,
            achievement_id=int(achievement.id),
        )
        self._session.add(post)
        await self._session.commit()
        await self._session.refresh(post)
        return post
