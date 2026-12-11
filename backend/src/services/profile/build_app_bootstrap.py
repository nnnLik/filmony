from __future__ import annotations

import asyncio
from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User
from services.cards.list_user_card_feed import ListUserCardFeedService, UserCardFeedPage
from services.profile.get_user_profile_counts import GetUserProfileCountsService, UserProfileCounts


@dataclass(frozen=True, slots=True)
class AppBootstrapDTO:
    """Cold-start payload: profile counts + first page of the personal mixed feed."""

    user: User
    counts: UserProfileCounts
    feed_for_you: UserCardFeedPage


@dataclass
class BuildAppBootstrapService:
    """Loads profile summary and the first page of «Для вас» feed in one round trip."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self,
        user: User,
        *,
        feed_limit: int = 20,
    ) -> AppBootstrapDTO:
        counts_coro = GetUserProfileCountsService(self._session).execute(user.id)
        feed_coro = ListUserCardFeedService(self._session).execute(
            user.id,
            None,
            feed_limit,
            feed_mode='default',
        )
        counts, feed_page = await asyncio.gather(counts_coro, feed_coro)
        return AppBootstrapDTO(user=user, counts=counts, feed_for_you=feed_page)
