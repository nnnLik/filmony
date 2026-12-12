from __future__ import annotations

import logging
from dataclasses import dataclass
from pathlib import Path
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from models.gate_access_request import GateAccessRequest
from models.user import User
from services.auth.dto import TelegramWebAppUser
from services.auth.upsert_telegram_user import UpsertTelegramUserService
from services.telegram.send_bot_message import SendTelegramBotMessageService

logger = logging.getLogger(__name__)

_APPROVED_PHOTO_PATH = Path(__file__).resolve().parents[3] / 'assets' / 'gate' / 'approved.jpg'


@dataclass
class ApproveGateAccessRequestService:
    """Promotes a gate applicant to a full ``User`` and notifies them in Telegram."""

    _session: AsyncSession
    _upsert_telegram_user: UpsertTelegramUserService
    _messenger: SendTelegramBotMessageService

    class GateAccessRequestNotFound(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(
            _session=session,
            _upsert_telegram_user=UpsertTelegramUserService(session),
            _messenger=SendTelegramBotMessageService.build(),
        )

    async def execute(self, gate_request_id: UUID) -> User:
        row = await self._session.get(GateAccessRequest, gate_request_id)
        if row is None:
            raise self.GateAccessRequestNotFound

        profile = TelegramWebAppUser(
            telegram_user_id=row.telegram_user_id,
            username=row.username,
            first_name=row.first_name,
            last_name=row.last_name,
            photo_url=row.photo_url,
            language_code=row.language_code,
        )
        user = await self._upsert_telegram_user.execute(profile)
        await self._session.delete(row)
        await self._session.commit()
        await self._session.refresh(user)

        await self._send_approved_photo(row.telegram_user_id)
        return user

    async def _send_approved_photo(self, telegram_user_id: int) -> None:
        if not _APPROVED_PHOTO_PATH.is_file():
            logger.warning('gate approved photo missing path=%s', _APPROVED_PHOTO_PATH)
            return
        try:
            photo_bytes = _APPROVED_PHOTO_PATH.read_bytes()
        except OSError:
            logger.warning('gate approved photo unreadable path=%s', _APPROVED_PHOTO_PATH)
            return

        try:
            await self._messenger.send_photo_bytes(
                telegram_user_id,
                photo_bytes,
                caption='Добро пожаловать в Filmony!',
                filename='approved.jpg',
                content_type='image/jpeg',
            )
        except SendTelegramBotMessageService.TelegramChatUnavailable:
            logger.info(
                'gate approve photo skipped chat unavailable telegram_user_id=%s',
                telegram_user_id,
            )
        except SendTelegramBotMessageService.TelegramBotMessageError:
            logger.warning(
                'gate approve photo delivery failed telegram_user_id=%s',
                telegram_user_id,
            )
