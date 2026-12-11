"""Print year-recap archetype titles for every eligible user (no snapshot write).

  docker exec -w /opt/app/src filmony-backend \\
    uv run python manage_preview_year_recap_archetypes.py --year 2026
"""

from __future__ import annotations

import argparse
import asyncio
import logging

from sqlalchemy import func, select

from core.database import get_session_factory
from models.user import User
from models.user_card import UserCard
from services.year_recap.build_year_recap import BuildYearRecapService
from services.year_recap.dto import year_bounds
from services.year_recap.select_archetype import rank_year_recap_personas

_log = logging.getLogger(__name__)


def _completion_timestamp():
    return func.coalesce(UserCard.completed_at, UserCard.created_at)


async def _run(*, year: int) -> None:
    factory = get_session_factory()
    year_start, year_end = year_bounds(year)
    db_start = year_start.replace(tzinfo=None)
    db_end = year_end.replace(tzinfo=None)

    async with factory() as session:
        rows = (
            await session.execute(
                select(User.id, User.telegram_user_id, User.username)
                .join(UserCard, UserCard.user_id == User.id)
                .where(
                    UserCard.is_planned.is_(False),
                    UserCard.rating >= 1,
                    _completion_timestamp() >= db_start,
                    _completion_timestamp() < db_end,
                )
                .distinct()
                .order_by(User.id.asc()),
            )
        ).all()

    _log.info('year=%s eligible_users=%s', year, len(rows))
    print('telegram_user_id\tusername\tuser_id\tarchetype\talt_personas')

    assigned_titles: set[str] = set()
    for user_id, telegram_user_id, username in rows:
        try:
            async with factory() as session:
                service = BuildYearRecapService(session)
                features, percentiles, selection = await service.select_archetype_for_user(
                    user_id,
                    year=year,
                    reserved_titles=frozenset(assigned_titles),
                )
        except BuildYearRecapService.RecapNotFound:
            continue

        assigned_titles.add(selection.title)
        alts = rank_year_recap_personas(features, percentiles, user_id=user_id, year=year)
        alt_text = ' | '.join(title for _score, title in alts[1:4])
        tg = telegram_user_id if telegram_user_id is not None else ''
        uname = username or ''
        print(f'{tg}\t{uname}\t{user_id}\t{selection.title}\t{alt_text}')

    _log.info('done')


def _configure_script_logging() -> None:
    logging.basicConfig(level=logging.INFO, format='%(message)s')


def main() -> None:
    _configure_script_logging()
    parser = argparse.ArgumentParser(description='Preview year recap archetypes per user.')
    parser.add_argument('--year', type=int, required=True)
    args = parser.parse_args()
    asyncio.run(_run(year=args.year))


if __name__ == '__main__':
    main()
