from __future__ import annotations

import datetime as dt
from uuid import UUID

import pytest

from services.year_recap.build_year_recap import (
    MIN_YEAR_RECAP_FILMS,
    BuildYearRecapService,
    _CardRow,
)

USER_ID = UUID('00000000-0000-0000-0000-000000000099')


def _film_row(card_id: int) -> _CardRow:
    when = dt.datetime(2026, 5, 1, 12, 0, tzinfo=dt.UTC)
    return _CardRow(
        card_id=card_id,
        film_id=card_id,
        catalog_item_id=None,
        game_id=None,
        provider='kinopoisk',
        title=f'Film {card_id}',
        poster_url=None,
        rating=8.0,
        year=2020,
        genres=('драма',),
        countries=('Россия',),
        director_id=1,
        director_name='Director',
        franchise_key=None,
        company='alone',
        mood_after='enjoyed',
        created_at=when,
        completed_at=when,
        rated_completed_at=when,
        rating_kinopoisk=None,
        rating_imdb=None,
        film_length=None,
        kinopoisk_id=1000 + card_id,
    )


def test_rated_films_in_year_counts_only_films() -> None:
    rows = [_film_row(1), _film_row(2)]
    rows.append(
        _CardRow(
            card_id=99,
            film_id=None,
            catalog_item_id=1,
            game_id=1,
            provider='game',
            title='Game',
            poster_url=None,
            rating=10.0,
            year=None,
            genres=(),
            countries=(),
            director_id=None,
            director_name=None,
            franchise_key=None,
            company='alone',
            mood_after='enjoyed',
            created_at=rows[0].created_at,
            completed_at=rows[0].completed_at,
            rated_completed_at=rows[0].rated_completed_at,
            rating_kinopoisk=None,
            rating_imdb=None,
            film_length=None,
            kinopoisk_id=None,
        )
    )
    assert BuildYearRecapService.rated_films_in_year(rows) == 2


def test_ensure_eligible_year_requires_min_films() -> None:
    rows = [_film_row(index) for index in range(MIN_YEAR_RECAP_FILMS - 1)]
    with pytest.raises(BuildYearRecapService.RecapNotFound):
        BuildYearRecapService._ensure_eligible_year(rows)

    ok_rows = [_film_row(index) for index in range(MIN_YEAR_RECAP_FILMS)]
    BuildYearRecapService._ensure_eligible_year(ok_rows)
