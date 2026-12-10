"""Celery application: broker Redis, workers (no beat)."""

from __future__ import annotations

import gc

from celery import Celery
from celery.signals import worker_before_create_process

from conf import settings

app = Celery('filmony')
app.conf.update(
    broker_url=settings.celery.broker_url,
    result_backend=settings.celery.result_backend,
    broker_connection_retry_on_startup=True,
    task_ignore_result=settings.celery.result_backend is None,
)


@worker_before_create_process.connect
def freeze_gc_before_worker_fork(
    **_: dict,
) -> None:
    """
    Freeze all current tracked objects and ignore them for future collections.
    This can be used before a POSIX fork() call to make the gc copy-on-write friendly.
    Explanation: https://www.youtube.com/watch?v=Hgw_RlCaIds
    """
    gc.collect()
    gc.freeze()


def _register_all_tasks(application: Celery) -> None:
    from tasks.achievement_notifications import (
        register_tasks as register_achievement_notifications_tasks,
    )
    from tasks.achievement_rarity import register_tasks as register_achievement_rarity_tasks
    from tasks.film_award_badges import register_tasks as register_film_award_badges_tasks
    from tasks.personal_digest import register_tasks as register_personal_digest_tasks
    from tasks.ping import register_tasks as register_ping_tasks
    from tasks.telegram_engagement import register_tasks as register_telegram_engagement_tasks
    from tasks.watch_party import register_tasks as register_watch_party_tasks
    from tasks.watch_session import register_tasks as register_watch_session_tasks

    register_ping_tasks(application)
    register_achievement_rarity_tasks(application)
    register_achievement_notifications_tasks(application)
    register_film_award_badges_tasks(application)
    register_personal_digest_tasks(application)
    register_telegram_engagement_tasks(application)
    register_watch_session_tasks(application)
    register_watch_party_tasks(application)


_register_all_tasks(app)
