"""Backfill achievement unlocks for every user against the v2 catalog.

Production (from repo root; backend container must be running):

  docker compose exec -w /opt/app filmony-backend alembic upgrade head
  make seed-achievements
  make backfill-achievements

Direct CLI (inside container):

  python src/manage_backfill_achievements.py [--dry-run] [--limit N]

Backfilled rows get ``notified_at = now()`` so the feature does not spam users with
retroactive Telegram messages for achievements they earned before it shipped.
"""

from __future__ import annotations

import argparse
import asyncio
import datetime as dt
import logging

from sqlalchemy import select

from core.database import get_session_factory
from models.user import User
from services.achievements.evaluate_achievements import EvaluateAchievementsService

_log = logging.getLogger(__name__)


async def _backfill(*, dry_run: bool, limit: int | None) -> tuple[int, int]:
    session_factory = get_session_factory()
    users_processed = 0
    unlocks_created = 0

    async with session_factory() as session:
        stmt = select(User.id).order_by(User.id)
        if limit is not None:
            stmt = stmt.limit(limit)
        user_ids = list((await session.execute(stmt)).scalars().all())

    for user_id in user_ids:
        async with session_factory() as session:
            if dry_run:
                users_processed += 1
                continue
            unlocked = await EvaluateAchievementsService.build(session).execute(
                user_id,
                trigger='card_created',
            )
            if unlocked:
                from models.user_achievement import UserAchievement

                now = dt.datetime.now(dt.UTC)
                await session.execute(
                    UserAchievement.__table__.update()
                    .where(
                        UserAchievement.user_id == user_id,
                        UserAchievement.notified_at.is_(None),
                    )
                    .values(notified_at=now)
                )
                await session.commit()
            unlocks_created += len(unlocked)
        users_processed += 1
        if users_processed % 100 == 0:
            _log.info('backfill progress: users=%d unlocks=%d', users_processed, unlocks_created)

    return users_processed, unlocks_created


async def _async_main(*, dry_run: bool, limit: int | None) -> None:
    users, unlocks = await _backfill(dry_run=dry_run, limit=limit)
    _log.info(
        'backfill achievements complete: users=%d unlocks=%d dry_run=%s',
        users,
        unlocks,
        dry_run,
    )


def main() -> None:
    parser = argparse.ArgumentParser(description='Backfill achievement unlocks')
    parser.add_argument('--dry-run', action='store_true')
    parser.add_argument('--limit', type=int, default=None)
    args = parser.parse_args()
    logging.basicConfig(level=logging.INFO)
    asyncio.run(_async_main(dry_run=args.dry_run, limit=args.limit))


if __name__ == '__main__':
    main()
