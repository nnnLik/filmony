from __future__ import annotations

import datetime as dt

from services.year_recap.build_year_recap import assign_slide_soundtracks
from tests.unit.services.year_recap.test_year_recap_slides import _card_row


def test_slide_soundtracks_follow_catalog_order() -> None:
    rows = [
        _card_row(
            card_id=2,
            rating=10.0,
            completed_at=dt.datetime(2026, 6, 1, tzinfo=dt.UTC),
            kinopoisk_id=358,
        ),
        _card_row(
            card_id=1,
            rating=10.0,
            completed_at=dt.datetime(2026, 5, 1, tzinfo=dt.UTC),
            kinopoisk_id=332,
        ),
        _card_row(
            card_id=3,
            rating=10.0,
            completed_at=dt.datetime(2026, 4, 1, tzinfo=dt.UTC),
            kinopoisk_id=42571,
            director_id=99,
        ),
        _card_row(
            card_id=4,
            rating=10.0,
            completed_at=dt.datetime(2026, 3, 1, tzinfo=dt.UTC),
            kinopoisk_id=591929,
        ),
        _card_row(
            card_id=5,
            rating=10.0,
            completed_at=dt.datetime(2026, 7, 1, tzinfo=dt.UTC),
            kinopoisk_id=None,
        ),
    ]
    assigned = assign_slide_soundtracks(rows, director_kinopoisk_id=99)
    assert assigned['cover']['kinopoisk_id'] == 358
    assert assigned['top_list']['kinopoisk_id'] == 332
    assert assigned['people']['kinopoisk_id'] == 42571
    assert assigned['archetype']['kinopoisk_id'] == 591929
    assert assigned['contrast'] == assigned['cover']
    assert assigned['share'] == assigned['cover']
    assert all(str(item['url']).endswith('.mp3') for item in assigned.values())


def test_cover_uses_catalogued_film_below_ten() -> None:
    rows = [
        _card_row(
            card_id=1,
            rating=8.5,
            completed_at=dt.datetime(2026, 6, 1, tzinfo=dt.UTC),
            kinopoisk_id=358,
        ),
    ]
    assigned = assign_slide_soundtracks(rows, director_kinopoisk_id=None)
    assert assigned['cover']['kinopoisk_id'] == 358


def test_unknown_film_does_not_get_a_loop() -> None:
    assigned = assign_slide_soundtracks(
        [
            _card_row(
                card_id=1,
                rating=10.0,
                completed_at=dt.datetime(2026, 1, 1, tzinfo=dt.UTC),
                kinopoisk_id=1,
            )
        ],
        director_kinopoisk_id=None,
    )
    assert assigned == {}
