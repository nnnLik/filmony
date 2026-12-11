from __future__ import annotations

import datetime as dt

from services.year_recap.build_year_recap import BuildYearRecapService, _CardRow


def _card_row(
    *,
    card_id: int,
    rating: float,
    completed_at: dt.datetime,
) -> _CardRow:
    return _CardRow(
        card_id=card_id,
        film_id=card_id,
        catalog_item_id=None,
        game_id=None,
        provider='kinopoisk',
        title=f'Film {card_id}',
        poster_url=f'https://example.com/{card_id}.jpg',
        rating=rating,
        year=2026,
        genres=('драма',),
        countries=('Россия',),
        director_id=None,
        director_name=None,
        franchise_key=None,
        company='alone',
        mood_after='enjoyed',
        created_at=completed_at,
        completed_at=completed_at,
        rated_completed_at=completed_at,
        rating_kinopoisk=None,
        rating_imdb=None,
        film_length=None,
    )


def test_top_films_sort_uses_later_completed_at_on_rating_tie() -> None:
    earlier = dt.datetime(2026, 1, 10, 12, 0, tzinfo=dt.UTC)
    later = dt.datetime(2026, 6, 15, 18, 0, tzinfo=dt.UTC)
    rows = [
        _card_row(card_id=1, rating=10.0, completed_at=earlier),
        _card_row(card_id=2, rating=10.0, completed_at=later),
        _card_row(card_id=3, rating=9.0, completed_at=later),
    ]

    service = BuildYearRecapService(_session=None)  # type: ignore[arg-type]
    top = service._build_top(rows, rows)

    assert [item.card_id for item in top.top_films_year] == [2, 1, 3]
