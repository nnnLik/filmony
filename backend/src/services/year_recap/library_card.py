"""Virtual profile-library entries for persisted year recaps."""

from __future__ import annotations

import datetime as dt
from uuid import UUID

from models.year_recap_snapshot import YearRecapSnapshot

YEAR_RECAP_VIRTUAL_CARD_ID_BASE = 2_100_000_000


def year_recap_virtual_card_id(year: int) -> int:
    return YEAR_RECAP_VIRTUAL_CARD_ID_BASE + year


def parse_year_recap_virtual_card_id(card_id: int) -> int | None:
    year = card_id - YEAR_RECAP_VIRTUAL_CARD_ID_BASE
    if year < 2000 or year > 2100:
        return None
    return year


def year_recap_season_end(recap_year: int) -> dt.datetime:
    return dt.datetime(recap_year + 1, 1, 15, 23, 59, 59, tzinfo=dt.UTC)


def is_year_recap_season_pinned(recap_year: int, *, now: dt.datetime | None = None) -> bool:
    now = now or dt.datetime.now(dt.UTC)
    return now <= year_recap_season_end(recap_year)


def recap_display_title(year: int) -> str:
    return f'Итоги {year}'


def snapshot_visible_in_library(
    snapshot: YearRecapSnapshot,
    *,
    viewer_user_id: UUID | None,
) -> bool:
    if snapshot.library_listed_at is None:
        return False
    return not (snapshot.is_hidden and snapshot.user_id != viewer_user_id)
