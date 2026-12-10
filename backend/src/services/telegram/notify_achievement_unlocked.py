"""Telegram DM when a user unlocks an achievement."""

from __future__ import annotations

import datetime as dt
import html
import logging
from dataclasses import dataclass
from typing import Any, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from core.database import disposable_async_session
from models.achievement import Achievement
from models.user import User
from models.user_achievement import UserAchievement
from services.telegram.engagement_delivery import deliver_engagement_html_message
from services.telegram.mini_app_link import html_achievement_deep_link_block

logger = logging.getLogger(__name__)

_KIND_LABELS = {
    'collection': 'Коллекция пройдена',
    'milestone': 'Новая веха',
    'marathon': 'Марафон',
}


def _format_rarity_line(achievement: Achievement) -> str | None:
    percent = achievement.rarity_percent
    if percent is None:
        return None
    value = float(percent)
    formatted = f'{value:.1f}' if value >= 0.1 else f'{value:.2f}'
    holders = int(achievement.holders_count)
    return f'Получили {formatted}% пользователей ({holders})'


def _format_context_line(context: dict[str, Any] | None) -> str | None:
    if not context:
        return None
    director = context.get('director_name')
    if director:
        return f'Режиссёр: {html.escape(str(director))}'
    franchise = context.get('franchise_label') or context.get('franchise_key')
    if franchise:
        return f'Франшиза: {html.escape(str(franchise))}'
    return None


@dataclass
class NotifyAchievementUnlockedService:
    """Sends one DM per unlock and marks the row as notified.

    ``notified_at`` makes delivery idempotent: retries and repeated evaluations never duplicate
    the message. Telegram failures are swallowed by ``deliver_engagement_html_message``.
    """

    async def execute(self, *, user_id: UUID, achievement_slug: str) -> None:
        async with disposable_async_session() as session:
            await self._execute_in_session(
                session,
                user_id=user_id,
                achievement_slug=achievement_slug,
            )

    async def _execute_in_session(
        self,
        session: AsyncSession,
        *,
        user_id: UUID,
        achievement_slug: str,
    ) -> None:
        row = (
            await session.execute(
                select(UserAchievement, Achievement)
                .join(Achievement, Achievement.id == UserAchievement.achievement_id)
                .where(
                    UserAchievement.user_id == user_id,
                    Achievement.slug == achievement_slug,
                )
            )
        ).one_or_none()
        if row is None:
            return
        user_achievement, achievement = row
        if user_achievement.notified_at is not None:
            return

        user = await session.get(User, user_id)
        if user is None or user.telegram_user_id is None:
            return

        body = self._build_message(achievement, user_achievement.unlock_context)
        await deliver_engagement_html_message(int(user.telegram_user_id), body)

        user_achievement.notified_at = dt.datetime.now(dt.UTC)
        await session.commit()

    def _build_message(
        self,
        achievement: Achievement,
        unlock_context: dict[str, Any] | None,
    ) -> str:
        kind_label = _KIND_LABELS.get(str(achievement.kind), 'Достижение')
        title = html.escape(achievement.title)
        lines = [f'🏆 <b>{kind_label}</b>', '', f'<b>{title}</b>']
        if achievement.description:
            lines.append(html.escape(achievement.description))
        context_line = _format_context_line(unlock_context)
        if context_line is not None:
            lines.append(context_line)
        rarity_line = _format_rarity_line(achievement)
        if rarity_line is not None:
            lines.append(rarity_line)
        lines.extend(['', html_achievement_deep_link_block(achievement.slug)])
        return '\n'.join(lines)

    @classmethod
    def build(cls) -> Self:
        return cls()


async def run_notify_achievement_unlocked_safe(
    *,
    user_id: UUID,
    achievement_slug: str,
) -> None:
    try:
        await NotifyAchievementUnlockedService.build().execute(
            user_id=user_id,
            achievement_slug=achievement_slug,
        )
    except Exception:
        logger.exception(
            'notify achievement unlocked failed user=%s slug=%s',
            user_id,
            achievement_slug,
        )
