from __future__ import annotations

import datetime as dt
import logging
from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User
from models.user_developer_mode import UserDeveloperMode

logger = logging.getLogger(__name__)


@dataclass
class SetDeveloperModeService:
    """Persists the developer mode toggle and emits a structured audit log."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user: User, *, enabled: bool) -> bool:
        row = (
            await self._session.execute(
                select(UserDeveloperMode).where(UserDeveloperMode.user_id == user.id)
            )
        ).scalar_one_or_none()

        if row is None:
            row = UserDeveloperMode(user_id=user.id, enabled=enabled)
            self._session.add(row)
        else:
            row.enabled = enabled
            row.updated_at = dt.datetime.now(dt.UTC)

        await self._session.commit()

        logger.info(
            'developer_mode.enabled' if enabled else 'developer_mode.disabled',
            extra={
                'user_id': str(user.id),
                'telegram_user_id': user.telegram_user_id,
                'action': 'enable' if enabled else 'disable',
            },
        )
        return enabled


def log_developer_feature_access(
    *,
    user_id: UUID,
    telegram_user_id: int,
    feature: str,
    path: str,
) -> None:
    """Structured audit log for a developer-only feature access."""
    logger.info(
        'developer_feature.access',
        extra={
            'user_id': str(user_id),
            'telegram_user_id': telegram_user_id,
            'feature': feature,
            'path': path,
        },
    )
