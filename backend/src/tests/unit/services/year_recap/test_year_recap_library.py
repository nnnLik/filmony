from __future__ import annotations

import datetime as dt

from models.catalog_item import CatalogProvider
from services.profile.list_user_cards import UserCardListItem
from services.year_recap.build_year_recap import _CardRow, _longest_streak_chain
from services.year_recap.library_card import is_year_recap_season_pinned, year_recap_virtual_card_id
from services.year_recap.map_library_to_list_items import merge_year_recaps_into_recent_page


def _row(card_id: int, day: dt.date) -> _CardRow:
    when = dt.datetime.combine(day, dt.time(12, 0), tzinfo=dt.UTC)
    return _CardRow(
        card_id=card_id,
        film_id=card_id,
        catalog_item_id=None,
        game_id=None,
        provider='kinopoisk',
        title=f'Film {card_id}',
        poster_url=f'https://example.com/{card_id}.jpg',
        rating=8.0,
        year=2026,
        genres=('драма',),
        countries=(),
        director_id=None,
        director_name=None,
        franchise_key=None,
        company='alone',
        mood_after='enjoyed',
        created_at=when,
        completed_at=when,
        rated_completed_at=when,
        rating_kinopoisk=None,
        rating_imdb=None,
        film_length=None,
        kinopoisk_id=card_id,
    )


def test_longest_streak_chain_returns_posters_for_run() -> None:
    rows = [
        _row(1, dt.date(2026, 3, 10)),
        _row(2, dt.date(2026, 3, 11)),
        _row(3, dt.date(2026, 3, 12)),
    ]
    length, chain, overflow = _longest_streak_chain(rows)
    assert length == 3
    assert overflow == 0
    assert len(chain) == 3
    assert chain[0]['poster_url'] == 'https://example.com/1.jpg'


def test_longest_streak_counts_fifteen_completion_days() -> None:
    rows = [_row(i, dt.date(2026, 3, day)) for i, day in enumerate(range(1, 16), start=1)]
    length, chain, overflow = _longest_streak_chain(rows)
    assert length == 15
    assert overflow == 8
    assert len(chain) == 7


def test_longest_streak_uses_completed_day_not_backfill_created_at() -> None:
    backfill_created = dt.datetime(2026, 1, 1, 12, 0, tzinfo=dt.UTC)
    rows = []
    for i, day in enumerate(range(1, 16), start=1):
        completed = dt.datetime.combine(dt.date(2026, 3, day), dt.time(20, 0), tzinfo=dt.UTC)
        rows.append(
            _CardRow(
                card_id=i,
                film_id=i,
                catalog_item_id=None,
                game_id=None,
                provider='kinopoisk',
                title=f'Film {i}',
                poster_url=f'https://example.com/{i}.jpg',
                rating=8.0,
                year=2026,
                genres=('драма',),
                countries=(),
                director_id=None,
                director_name=None,
                franchise_key=None,
                company='alone',
                mood_after='enjoyed',
                created_at=backfill_created,
                completed_at=completed,
                rated_completed_at=completed,
                rating_kinopoisk=None,
                rating_imdb=None,
                film_length=None,
                kinopoisk_id=i,
            )
        )
    length, _, _ = _longest_streak_chain(rows)
    assert length == 15


def test_merge_pins_season_recap_first() -> None:
    recap = UserCardListItem(
        id=year_recap_virtual_card_id(2026),
        provider=CatalogProvider.no_provider,
        external_id='year-recap:2026',
        film_id=None,
        film_kinopoisk_id=None,
        film_genres=[],
        film_primary_director_kinopoisk_id=None,
        film_primary_director_name=None,
        film_title='Итоги 2026',
        film_year=2026,
        release_year=2026,
        release_date=None,
        film_poster_url=None,
        catalog_item_id=None,
        display_title='Итоги 2026',
        display_cover_url=None,
        rating=0.0,
        company='alone',
        mood_before='relax',
        mood_after='enjoyed',
        watch_note='',
        custom_tags=[],
        updated_at=dt.datetime(2026, 12, 1, tzinfo=dt.UTC),
        is_favorite=False,
        category_id=0,
        category_name='Фильмы',
        audio_url=None,
        year_recap_year=2026,
        year_recap_pinned=True,
    )
    card_items = [
        UserCardListItem(
            id=99,
            provider=CatalogProvider.kinopoisk,
            external_id='1',
            film_id=1,
            film_kinopoisk_id=1,
            film_genres=[],
            film_primary_director_kinopoisk_id=None,
            film_primary_director_name=None,
            film_title='New',
            film_year=2026,
            release_year=2026,
            release_date=None,
            film_poster_url=None,
            catalog_item_id=None,
            display_title='New',
            display_cover_url=None,
            rating=9.0,
            company='alone',
            mood_before='relax',
            mood_after='enjoyed',
            watch_note='',
            custom_tags=[],
            updated_at=dt.datetime(2026, 12, 31, tzinfo=dt.UTC),
            is_favorite=False,
            category_id=1,
            category_name='Фильмы',
            audio_url=None,
        )
    ]
    merged = merge_year_recaps_into_recent_page([recap], card_items, limit=5)
    assert merged[0].year_recap_year == 2026


def test_season_pinned_until_mid_january() -> None:
    assert is_year_recap_season_pinned(
        2026,
        now=dt.datetime(2027, 1, 10, tzinfo=dt.UTC),
    )
    assert not is_year_recap_season_pinned(
        2026,
        now=dt.datetime(2027, 1, 20, tzinfo=dt.UTC),
    )
