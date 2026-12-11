"""Maps year recap snapshots to profile library list rows."""

from __future__ import annotations

import datetime as dt
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.catalog_item import CatalogProvider
from models.user_card_category import DEFAULT_USER_CARD_CATEGORY_NAME
from models.year_recap_snapshot import YearRecapSnapshot
from services.profile.list_user_cards import UserCardListItem
from services.year_recap.build_year_recap import BuildYearRecapService
from services.year_recap.library_card import (
    is_year_recap_season_pinned,
    recap_display_title,
    snapshot_visible_in_library,
    year_recap_virtual_card_id,
)


async def load_year_recap_library_items(
    session: AsyncSession,
    user_id: UUID,
    *,
    viewer_user_id: UUID | None,
    now: dt.datetime | None = None,
) -> list[UserCardListItem]:
    now = now or dt.datetime.now(dt.UTC)
    rows = (
        (
            await session.execute(
                select(YearRecapSnapshot)
                .where(YearRecapSnapshot.user_id == user_id)
                .order_by(YearRecapSnapshot.year.desc())
            )
        )
        .scalars()
        .all()
    )

    builder = BuildYearRecapService.build(session)
    items: list[UserCardListItem] = []
    for snapshot in rows:
        if not snapshot_visible_in_library(snapshot, viewer_user_id=viewer_user_id):
            continue
        if not await builder.is_eligible(user_id, year=snapshot.year):
            continue
        listed_at = snapshot.library_listed_at or snapshot.computed_at
        title = recap_display_title(snapshot.year)
        items.append(
            UserCardListItem(
                id=year_recap_virtual_card_id(snapshot.year),
                provider=CatalogProvider.no_provider,
                external_id=f'year-recap:{snapshot.year}',
                film_id=None,
                film_kinopoisk_id=None,
                film_genres=[],
                film_primary_director_kinopoisk_id=None,
                film_primary_director_name=None,
                film_title=title,
                film_year=snapshot.year,
                release_year=snapshot.year,
                release_date=None,
                film_poster_url=None,
                catalog_item_id=None,
                display_title=title,
                display_cover_url=None,
                rating=0.0,
                company='alone',
                mood_before='relax',
                mood_after='enjoyed',
                watch_note='',
                custom_tags=[],
                updated_at=listed_at,
                is_favorite=False,
                category_id=0,
                category_name=DEFAULT_USER_CARD_CATEGORY_NAME,
                audio_url=None,
                year_recap_year=snapshot.year,
                year_recap_pinned=is_year_recap_season_pinned(snapshot.year, now=now),
            )
        )
    return items


def merge_year_recaps_into_recent_page(
    recap_items: list[UserCardListItem],
    card_items: list[UserCardListItem],
    *,
    limit: int,
) -> list[UserCardListItem]:
    """Pinned season recaps first; otherwise merge by ``updated_at`` (library listed time)."""
    if not recap_items:
        return card_items[:limit]

    pinned = [item for item in recap_items if item.year_recap_pinned]
    unpinned = [item for item in recap_items if not item.year_recap_pinned]

    if pinned:
        merged = pinned + card_items
        return merged[:limit]

    pool = sorted(
        [*unpinned, *card_items],
        key=lambda item: (item.updated_at, item.id),
        reverse=True,
    )
    return pool[:limit]
