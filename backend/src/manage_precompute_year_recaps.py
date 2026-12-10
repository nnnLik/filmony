"""Precompute year recap snapshots for users with rated activity in a calendar year.

  docker exec -w /opt/app/src filmony-backend \\
    uv run python manage_precompute_year_recaps.py --year 2026

Options: --dry-run, --limit N, --force, --telegram-user-id ID, --sleep SEC
"""

from __future__ import annotations

import argparse
import asyncio
import datetime as dt
import logging
from uuid import UUID

from sqlalchemy import delete, func, select

from core.database import get_session_factory
from models.user import User
from models.user_card import UserCard
from models.year_recap_snapshot import YearRecapSnapshot
from services.year_recap.build_year_recap import BuildYearRecapService
from services.year_recap.dto import year_bounds
from services.year_recap.get_or_build_year_recap import GetOrBuildYearRecapService

_log = logging.getLogger(__name__)


def _configure_script_logging() -> None:
    logging.basicConfig(level=logging.INFO, format='%(message)s')


def _completion_timestamp():
    return func.coalesce(UserCard.completed_at, UserCard.created_at)


async def _user_ids_for_year(
    session,
    *,
    year: int,
    limit: int | None,
    telegram_user_id: int | None,
) -> list[UUID]:
    year_start, year_end = year_bounds(year)
    db_start = year_start.replace(tzinfo=None)
    db_end = year_end.replace(tzinfo=None)

    stmt = (
        select(User.id)
        .join(UserCard, UserCard.user_id == User.id)
        .where(
            UserCard.is_planned.is_(False),
            UserCard.rating >= 1,
            _completion_timestamp() >= db_start,
            _completion_timestamp() < db_end,
        )
        .distinct()
        .order_by(User.id.asc())
    )
    if telegram_user_id is not None:
        stmt = stmt.where(User.telegram_user_id == telegram_user_id)
    if limit is not None:
        stmt = stmt.limit(limit)

    result = await session.execute(stmt)
    return list(result.scalars().all())


async def _run(
    *,
    year: int,
    dry_run: bool,
    limit: int | None,
    force: bool,
    telegram_user_id: int | None,
    sleep_s: float,
) -> None:
    factory = get_session_factory()
    async with factory() as session:
        user_ids = await _user_ids_for_year(
            session,
            year=year,
            limit=limit,
            telegram_user_id=telegram_user_id,
        )

    _log.info(
        'year=%s users_to_process=%s dry_run=%s force=%s', year, len(user_ids), dry_run, force
    )
    if not user_ids:
        return

    built = 0
    skipped = 0
    missing = 0
    errors = 0

    for index, user_id in enumerate(user_ids, start=1):
        async with factory() as session:
            if force:
                if dry_run:
                    _log.info('[dry-run] would delete snapshot user=%s year=%s', user_id, year)
                else:
                    await session.execute(
                        delete(YearRecapSnapshot).where(
                            YearRecapSnapshot.user_id == user_id,
                            YearRecapSnapshot.year == year,
                        )
                    )
                    await session.commit()

            existing = (
                await session.execute(
                    select(YearRecapSnapshot.id).where(
                        YearRecapSnapshot.user_id == user_id,
                        YearRecapSnapshot.year == year,
                    )
                )
            ).scalar_one_or_none()

            if existing is not None and not force:
                skipped += 1
                if index % 50 == 0:
                    _log.info(
                        'progress %s/%s built=%s skipped=%s missing=%s',
                        index,
                        len(user_ids),
                        built,
                        skipped,
                        missing,
                    )
                continue

            if dry_run:
                _log.info('[dry-run] would build recap user=%s year=%s', user_id, year)
                built += 1
                continue

            try:
                await GetOrBuildYearRecapService.build(session).execute(user_id, year=year)
            except BuildYearRecapService.RecapNotFound:
                missing += 1
                _log.warning('no recap data user=%s year=%s', user_id, year)
                continue
            except Exception:
                errors += 1
                _log.exception('failed user=%s year=%s', user_id, year)
                continue

            built += 1
            if index % 25 == 0 or index == len(user_ids):
                _log.info(
                    'progress %s/%s built=%s skipped=%s missing=%s errors=%s',
                    index,
                    len(user_ids),
                    built,
                    skipped,
                    missing,
                    errors,
                )

        if sleep_s > 0:
            await asyncio.sleep(sleep_s)

    _log.info('done built=%s skipped=%s missing=%s errors=%s', built, skipped, missing, errors)


def main() -> None:
    parser = argparse.ArgumentParser(description='Precompute year recap snapshots')
    parser.add_argument('--year', type=int, default=dt.datetime.now(dt.UTC).year)
    parser.add_argument('--dry-run', action='store_true')
    parser.add_argument('--limit', type=int, default=None)
    parser.add_argument(
        '--force', action='store_true', help='Delete and rebuild existing snapshots'
    )
    parser.add_argument(
        '--telegram-user-id',
        type=int,
        default=None,
        help='Only process one allowlisted user (Telegram id)',
    )
    parser.add_argument('--sleep', type=float, default=0.0)
    args = parser.parse_args()
    _configure_script_logging()
    asyncio.run(
        _run(
            year=args.year,
            dry_run=args.dry_run,
            limit=args.limit,
            force=args.force,
            telegram_user_id=args.telegram_user_id,
            sleep_s=max(0.0, args.sleep),
        ),
    )


if __name__ == '__main__':
    main()
