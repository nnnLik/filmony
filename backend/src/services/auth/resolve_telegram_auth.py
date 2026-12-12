from __future__ import annotations

from dataclasses import dataclass
from typing import Literal, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.gate_access_request import GateAccessRequest
from models.user import User
from services.auth.dto import TelegramWebAppUser
from services.auth.issue_session_jwt import IssueSessionJwtService
from services.gate.issue_gate_session_jwt import IssueGateSessionJwtService
from services.gate.upsert_gate_access_request import UpsertGateAccessRequestService


@dataclass(frozen=True, slots=True)
class ResolveTelegramAuthResult:
    account_kind: Literal['member', 'gate_pending']
    access_token: str
    user: User | None = None
    gate_request: GateAccessRequest | None = None

    @property
    def gate_request_id(self) -> UUID | None:
        return self.gate_request.id if self.gate_request is not None else None


@dataclass
class ResolveTelegramAuthService:
    """Issues member or gate session credentials after verified Telegram login."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, profile: TelegramWebAppUser) -> ResolveTelegramAuthResult:
        result = await self._session.execute(
            select(User).where(User.telegram_user_id == profile.telegram_user_id),
        )
        user = result.scalar_one_or_none()
        if user is not None:
            token = IssueSessionJwtService().execute(user.id)
            return ResolveTelegramAuthResult(
                account_kind='member',
                access_token=token,
                user=user,
            )

        gate_request = await UpsertGateAccessRequestService.build(self._session).execute(profile)
        token = IssueGateSessionJwtService().execute(gate_request.id)
        return ResolveTelegramAuthResult(
            account_kind='gate_pending',
            access_token=token,
            gate_request=gate_request,
        )
