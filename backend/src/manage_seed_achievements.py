"""Seed achievement catalog rows: tiered families plus one row per collection.

Production (from repo root; backend container must be running):

  docker compose exec -w /opt/app filmony-backend alembic upgrade head
  make seed-achievements

Direct CLI (inside container):

  python src/manage_seed_achievements.py [--dry-run]

Idempotent: upserts ``Achievement`` rows keyed by ``slug``.
"""

from __future__ import annotations

import argparse
import asyncio
import logging

from sqlalchemy import delete, select
from sqlalchemy.dialects.postgresql import insert as pg_insert

from const.achievements import (
    ACHIEVEMENT_TIER_CATALOG,
    RETIRED_STAMP_PREFIXES,
)
from core.database import get_session_factory
from models.achievement import Achievement, AchievementKind
from models.collection import Collection

_log = logging.getLogger(__name__)


def _achievement_description(collection: Collection) -> str:
    if collection.description:
        return collection.description
    return f'Завершите коллекцию «{collection.title}» на 100%.'


def _tier_values(definition) -> dict[str, object]:
    return {
        'slug': definition.slug,
        'kind': definition.kind,
        'family_slug': definition.family_slug,
        'tier': definition.tier,
        'target_value': definition.target_value,
        'progress_metric': definition.progress_metric,
        'sort_order': definition.sort_order,
        'collection_slug': None,
        'title': definition.title,
        'description': definition.description,
        'icon_key': definition.icon_key,
    }


def _collection_values(collection: Collection) -> dict[str, object]:
    return {
        'slug': collection.slug,
        'kind': AchievementKind.collection,
        'family_slug': None,
        'tier': None,
        'target_value': None,
        'progress_metric': None,
        'sort_order': 1000,
        'collection_slug': collection.slug,
        'title': collection.title,
        'description': _achievement_description(collection),
        'icon_key': collection.kind.value,
    }


def _is_retired(slug: str) -> bool:
    return any(slug.startswith(prefix) for prefix in RETIRED_STAMP_PREFIXES)


async def _seed(*, dry_run: bool) -> int:
    session_factory = get_session_factory()
    upserted = 0
    async with session_factory() as session:
        collections = list(
            (await session.execute(select(Collection).order_by(Collection.slug))).scalars().all()
        )
        rows = [_tier_values(definition) for definition in ACHIEVEMENT_TIER_CATALOG]
        rows.extend(_collection_values(collection) for collection in collections)

        for values in rows:
            slug = str(values['slug'])
            if dry_run:
                _log.info('would upsert achievement slug=%s', slug)
                upserted += 1
                continue
            stmt = (
                pg_insert(Achievement)
                .values(**values)
                .on_conflict_do_update(
                    index_elements=['slug'],
                    set_={
                        'kind': values['kind'],
                        'family_slug': values['family_slug'],
                        'tier': values['tier'],
                        'target_value': values['target_value'],
                        'progress_metric': values['progress_metric'],
                        'sort_order': values['sort_order'],
                        'collection_slug': values['collection_slug'],
                        'title': values['title'],
                        'description': values['description'],
                        'icon_key': values['icon_key'],
                    },
                )
            )
            await session.execute(stmt)
            upserted += 1

        if not dry_run:
            existing = (await session.execute(select(Achievement.slug))).scalars().all()
            retired = [slug for slug in existing if _is_retired(str(slug))]
            if retired:
                await session.execute(delete(Achievement).where(Achievement.slug.in_(retired)))
                _log.info('removed retired achievement rows: %s', retired)
            await session.commit()
    return upserted


async def _async_main(*, dry_run: bool) -> None:
    count = await _seed(dry_run=dry_run)
    _log.info('seed achievements complete: rows=%d dry_run=%s', count, dry_run)


def main() -> None:
    parser = argparse.ArgumentParser(description='Seed achievement catalog')
    parser.add_argument('--dry-run', action='store_true')
    args = parser.parse_args()
    logging.basicConfig(level=logging.INFO)
    asyncio.run(_async_main(dry_run=args.dry_run))


if __name__ == '__main__':
    main()
