from __future__ import annotations

import datetime as dt
from dataclasses import dataclass
from typing import Self

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.gate_access_request import GateAccessRequest
from services.auth.dto import TelegramWebAppUser


@dataclass
class UpsertGateAccessRequestService:
    """Persist or refresh a pending gate row from verified Telegram profile data."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, profile: TelegramWebAppUser) -> GateAccessRequest:
        now = dt.datetime.now(dt.UTC)
        result = await self._session.execute(
            select(GateAccessRequest).where(
                GateAccessRequest.telegram_user_id == profile.telegram_user_id,
            ),
        )
        row = result.scalar_one_or_none()
        if row is None:
            row = GateAccessRequest(
                telegram_user_id=profile.telegram_user_id,
                username=profile.username,
                first_name=profile.first_name,
                last_name=profile.last_name,
                photo_url=profile.photo_url,
                language_code=profile.language_code,
            )
            self._session.add(row)
        else:
            row.username = profile.username
            row.first_name = profile.first_name
            row.last_name = profile.last_name
            row.photo_url = profile.photo_url
            row.language_code = profile.language_code
            row.updated_at = now

        await self._session.commit()
        await self._session.refresh(row)
        return row
