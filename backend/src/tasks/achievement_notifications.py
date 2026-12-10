"""Celery tasks: Telegram notifications for achievement unlocks.

Enqueued after the card/collection request commits, one task per user with the slugs unlocked
in that request. Delivery is idempotent via ``UserAchievement.notified_at``.
"""

from __future__ import annotations

import asyncio
import concurrent.futures
import logging
from uuid import UUID

import orjson
from celery import Celery

from services.telegram.notify_achievement_unlocked import run_notify_achievement_unlocked_safe

logger = logging.getLogger(__name__)


def _run_async_isolated(coro) -> None:
    def _runner() -> None:
        asyncio.run(coro)

    with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
        fut = pool.submit(_runner)
        fut.result(timeout=120)


async def _notify_unlocked_async(user_id: UUID, achievement_slugs: list[str]) -> None:
    for slug in achievement_slugs:
        await run_notify_achievement_unlocked_safe(user_id=user_id, achievement_slug=slug)


def register_tasks(app: Celery) -> None:
    @app.task(name='tasks.achievements.notify_unlocked')
    def notify_achievement_unlocked_task(user_id: str, achievement_slugs_json: str) -> None:
        try:
            raw = orjson.loads(achievement_slugs_json)
            slugs = [str(slug) for slug in raw if str(slug).strip()]
            if not slugs:
                return
            _run_async_isolated(_notify_unlocked_async(UUID(user_id), slugs))
        except Exception:
            logger.exception('celery task notify_achievement_unlocked_task failed')
