from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import func as sa_func
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User
from models.user_card import UserCard
from services.search.search_user_suggestions import SuggestedUserProfile


@dataclass
class ListCommunityMembersService:
    """All community members except the viewer, with rated card counts."""

    _session: AsyncSession

    DEFAULT_LIMIT: int = 200
    MAX_LIMIT: int = 500

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self, viewer_user_id: UUID, limit: int | None = None
    ) -> list[SuggestedUserProfile]:
        capped = self.DEFAULT_LIMIT if limit is None else max(1, min(limit, self.MAX_LIMIT))
        stmt = (
            select(User)
            .where(User.id != viewer_user_id)
            .order_by(User.display_name.asc().nulls_last(), User.profile_slug.asc())
            .limit(capped)
        )
        users = (await self._session.execute(stmt)).scalars().all()
        if not users:
            return []

        user_ids = [u.id for u in users]
        stats = await self._movie_card_stats_for_users(user_ids)
        out: list[SuggestedUserProfile] = []
        for user in users:
            cnt, avg = stats.get(user.id, (0, None))
            out.append(
                SuggestedUserProfile(
                    id=user.id,
                    profile_slug=user.profile_slug,
                    username=user.username,
                    display_name=user.display_name,
                    photo_url=user.photo_url,
                    movie_cards_count=cnt,
                    average_rating=avg,
                ),
            )
        return out

    async def _movie_card_stats_for_users(
        self,
        user_ids: list[UUID],
    ) -> dict[UUID, tuple[int, float | None]]:
        stmt = (
            select(UserCard.user_id, sa_func.count().label('cnt'), sa_func.avg(UserCard.rating))
            .where(UserCard.user_id.in_(user_ids))
            .where(UserCard.is_planned.is_(False))
            .group_by(UserCard.user_id)
        )
        res = await self._session.execute(stmt)
        out: dict[UUID, tuple[int, float | None]] = {}
        for uid, cnt, avg in res.all():
            n = int(cnt)
            if n <= 0:
                out[uid] = (0, None)
            else:
                out[uid] = (n, round(float(avg), 2) if avg is not None else None)
        return out
