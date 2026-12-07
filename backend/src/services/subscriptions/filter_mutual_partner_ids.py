"""Filter a batch of user ids down to the viewer's mutual subscription partners.

Batch endpoints (watching-now, taste-quiz knowledge) otherwise let any
authenticated user profile arbitrary users by UUID. Restrict results to users
the viewer mutually follows.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user_subscription import UserSubscription


@dataclass
class FilterMutualPartnerIdsService:
    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, *, viewer_user_id: UUID, candidate_ids: list[UUID]) -> set[UUID]:
        unique = set(candidate_ids)
        if not unique:
            return set()

        # The viewer may ask about themselves (e.g. their own quiz progress).
        others = unique - {viewer_user_id}
        if not others:
            return {viewer_user_id} if viewer_user_id in unique else set()

        following = (
            await self._session.execute(
                select(UserSubscription.following_user_id).where(
                    UserSubscription.follower_user_id == viewer_user_id,
                    UserSubscription.following_user_id.in_(others),
                )
            )
        ).scalars()
        followed = set(following)

        followers: set[UUID] = set()
        if followed:
            followers = set(
                (
                    await self._session.execute(
                        select(UserSubscription.follower_user_id).where(
                            UserSubscription.following_user_id == viewer_user_id,
                            UserSubscription.follower_user_id.in_(followed),
                        )
                    )
                ).scalars()
            )

        allowed = followed & followers
        if viewer_user_id in unique:
            allowed.add(viewer_user_id)
        return allowed
