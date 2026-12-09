from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user_developer_mode import UserDeveloperMode


@dataclass
class GetDeveloperModeService:
    """Reads the persisted developer mode toggle for a user."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID) -> bool:
        enabled = (
            await self._session.execute(
                select(UserDeveloperMode.enabled).where(UserDeveloperMode.user_id == user_id)
            )
        ).scalar_one_or_none()
        return bool(enabled)
