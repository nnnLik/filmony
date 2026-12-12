from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User


@dataclass
class AssertMutualWatchPartnerService:
    """Ensures watch_with_user_id refers to another existing user (friends-only network)."""

    _session: AsyncSession

    class WatchWithUserNotFoundError(Exception):
        pass

    class NotMutualWatchPartnerError(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self,
        *,
        actor_user_id: UUID,
        watch_with_user_id: UUID,
    ) -> None:
        if watch_with_user_id == actor_user_id:
            raise self.NotMutualWatchPartnerError

        partner = await self._session.get(User, watch_with_user_id)
        if partner is None:
            raise self.WatchWithUserNotFoundError
