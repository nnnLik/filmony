"""Rewrite legacy reaction/spoiler markup in stored text to `:shortcode:` and `||…||`.

  docker compose exec -w /opt/app backend \\
    python src/manage_migrate_legacy_markup.py --dry-run

  docker compose exec -w /opt/app backend \\
    python src/manage_migrate_legacy_markup.py --apply
"""

from __future__ import annotations

import argparse
import asyncio
import logging

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from core.database import get_session_factory
from models.card_comment import CardComment
from models.feed_post import FeedPost
from models.feed_post_comment import FeedPostComment
from models.reaction_type import ReactionType
from models.taste_quiz_session_card import TasteQuizSessionCard
from models.user_card import UserCard
from services.text.markup_format import text_contains_legacy_markup
from services.text.stored_markup import (
    StoredMarkupMigrationError,
    canonicalize_stored_markup,
)

_log = logging.getLogger(__name__)

_TABLE_SPECS: list[tuple[str, type, str]] = [
    ('card_comment', CardComment, 'text'),
    ('feed_post_comment', FeedPostComment, 'text'),
    ('feed_post', FeedPost, 'body'),
    ('user_card', UserCard, 'watch_note'),
    ('taste_quiz_session_card', TasteQuizSessionCard, 'snapshot_watch_note'),
]


def _configure_script_logging() -> None:
    logging.basicConfig(level=logging.INFO, format='%(message)s')


def _column_text(row: object, attr: str) -> str:
    value = getattr(row, attr)
    if value is None:
        return ''
    return str(value)


async def _load_catalog(session: AsyncSession) -> tuple[dict[int, str], set[str]]:
    rows = (await session.execute(select(ReactionType.id, ReactionType.shortcode))).all()
    id_to_shortcode = {int(row_id): str(shortcode) for row_id, shortcode in rows}
    return id_to_shortcode, set(id_to_shortcode.values())


async def _run(*, apply: bool) -> int:
    _configure_script_logging()
    factory = get_session_factory()
    mode = 'apply' if apply else 'dry-run'
    _log.info('=== Legacy markup migration (%s) ===', mode)

    async with factory() as session:
        id_to_shortcode, known_shortcodes = await _load_catalog(session)

    scanned = 0
    candidates = 0
    updated = 0
    skipped_errors: list[str] = []

    for table_name, model, column in _TABLE_SPECS:
        async with factory() as session:
            rows = (await session.execute(select(model))).scalars().all()
        for row in rows:
            scanned += 1
            original = _column_text(row, column)
            if original == '' or not text_contains_legacy_markup(original):
                continue
            candidates += 1
            row_id = row.id
            try:
                canonical = canonicalize_stored_markup(
                    original,
                    id_to_shortcode=id_to_shortcode,
                    known_shortcodes=known_shortcodes,
                )
            except StoredMarkupMigrationError as e:
                skipped_errors.append(f'{table_name} id={row_id}: {e}')
                continue
            if canonical == original:
                continue
            updated += 1
            _log.info(
                '%s id=%s: %r -> %r',
                table_name,
                row_id,
                original[:80],
                canonical[:80],
            )
            if apply:
                async with factory() as session:
                    locked = await session.get(model, row_id)
                    if locked is None:
                        continue
                    setattr(locked, column, canonical)
                    await session.commit()

    _log.info('Scanned rows: %s', scanned)
    _log.info('Rows with legacy markup: %s', candidates)
    _log.info('Rows to rewrite: %s', updated)
    if skipped_errors:
        _log.info('Skipped (errors): %s', len(skipped_errors))
        for line in skipped_errors[:20]:
            _log.info('  %s', line)
        if len(skipped_errors) > 20:
            _log.info('  … and %s more', len(skipped_errors) - 20)

    return 1 if skipped_errors else 0


def main() -> None:
    parser = argparse.ArgumentParser(description='Migrate legacy markup in stored text fields.')
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument('--dry-run', action='store_true', help='Report counts and samples only')
    group.add_argument('--apply', action='store_true', help='Persist canonical text')
    args = parser.parse_args()
    exit_code = asyncio.run(_run(apply=args.apply))
    raise SystemExit(exit_code)


if __name__ == '__main__':
    main()
