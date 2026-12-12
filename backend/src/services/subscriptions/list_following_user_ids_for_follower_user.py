"""Resolve following user ids for a subscriber (friends-only: every other member)."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User


@dataclass
class ListFollowingUserIdsForFollowerUserService:
    """Lists distinct users other than ``follower_user_id``."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, follower_user_id: UUID) -> tuple[UUID, ...]:
        stmt = (
            select(User.id)
            .where(User.id != follower_user_id)
            .order_by(User.id.asc())
        )
        rows = (await self._session.execute(stmt)).scalars().all()
        return tuple(dict.fromkeys(rows))
