from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from models.gate_access_request import GateAccessRequest


@dataclass
class RequestGateAccessCoolService:
    """Marks that the applicant pressed «Я крутой» on the gate screen."""

    _session: AsyncSession

    class GateAccessRequestNotFound(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, gate_request_id: UUID) -> GateAccessRequest:
        row = await self._session.get(GateAccessRequest, gate_request_id)
        if row is None:
            raise self.GateAccessRequestNotFound

        now = dt.datetime.now(dt.UTC)
        if row.cool_requested_at is None:
            row.cool_requested_at = now
            row.updated_at = now
            await self._session.commit()
            await self._session.refresh(row)
        return row
