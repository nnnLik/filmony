from __future__ import annotations

from dataclasses import dataclass
from typing import Self

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.gate_access_request import GateAccessRequest


@dataclass
class ListPendingGateAccessRequestsService:
    """Returns all gate rows waiting for developer approval."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self) -> list[GateAccessRequest]:
        result = await self._session.execute(
            select(GateAccessRequest).order_by(GateAccessRequest.created_at.asc()),
        )
        return list(result.scalars().all())
