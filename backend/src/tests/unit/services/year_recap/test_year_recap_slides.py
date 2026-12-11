from __future__ import annotations

import dataclasses
import datetime as dt

import pytest

from services.year_recap.build_year_recap import (
    PAYLOAD_VERSION,
    BuildYearRecapService,
    _CardRow,
    _director_twist_line,
    _first_rating_10_for_slide,
    _mosaic_posters,
    _streak_twist_line,
    _year_activity_heatmap_payload,
)
from services.year_recap.dto import (
    YearRecapActivity,
    YearRecapArchive,
    YearRecapContrast,
    YearRecapFilmItem,
    YearRecapFirsts,
    YearRecapMonthBar,
    YearRecapPeople,
    YearRecapTaste,
    YearRecapTop,
)


def _card_row(
    *,
    card_id: int,
    rating: float,
    completed_at: dt.datetime,
    genres: tuple[str, ...] = ('драма',),
    poster_url: str | None = None,
    kinopoisk_id: int | None = None,
    director_id: int | None = None,
    rating_kinopoisk: float | None = None,
) -> _CardRow:
    return _CardRow(
        card_id=card_id,
        film_id=card_id,
        catalog_item_id=None,
        game_id=None,
        provider='kinopoisk',
        title=f'Film {card_id}',
        poster_url=poster_url or f'https://example.com/poster-{card_id}.jpg',
        rating=rating,
        year=2026,
        genres=genres,
        countries=('Россия',),
        director_id=director_id,
        director_name=None,
        franchise_key=None,
        company='alone',
        mood_after='enjoyed',
        created_at=completed_at,
        completed_at=completed_at,
        rated_completed_at=completed_at,
        rating_kinopoisk=rating_kinopoisk,
        rating_imdb=None,
        film_length=None,
        kinopoisk_id=kinopoisk_id,
    )


def _minimal_slide_fixtures() -> tuple[
    YearRecapActivity,
    YearRecapArchive,
    YearRecapTaste,
    YearRecapPeople,
    YearRecapContrast,
    YearRecapTop,
    YearRecapFirsts,
]:
    activity = YearRecapActivity(
        cards_year=3,
        ratings_year=3,
        comments_year=0,
        reactions_year=0,
        posts_year=0,
        coview_year=0,
        quiz_sessions_year=0,
        active_months=2,
        monthly_bars=[YearRecapMonthBar(month=m, count=0) for m in range(1, 13)],
        peak_month=6,
        max_day_cards=2,
        burst_days=0,
        backfill_share=0.0,
        night_share=0.0,
        weekend_share=0.0,
        longest_streak=1,
    )
    archive = YearRecapArchive(
        total_cards=5,
        film_cards=3,
        game_cards=0,
        youtube_cards=0,
        manual_cards=0,
        archive_min_year=2020,
        archive_max_year=2026,
        decade_count=2,
        country_count=1,
        oldest_film=None,
        newest_film=None,
    )
    taste = YearRecapTaste(
        genre_breakdown=[],
        decade_breakdown=[],
        country_breakdown=[],
        tag_breakdown=[],
        mood_breakdown=[],
        company_breakdown=[],
    )
    people = YearRecapPeople(
        director_breakdown=[],
        actor_breakdown=[],
        franchise_breakdown=[],
    )
    contrast = YearRecapContrast(
        avg_user_rating=8.0,
        avg_kinopoisk=None,
        avg_imdb=None,
        delta_kinopoisk=None,
        delta_imdb=None,
        most_underrated=None,
        most_overrated=None,
    )
    top = YearRecapTop(
        top_films_year=[],
        top_films_all_time=[],
        top_games=[],
        top_youtube=[],
    )
    firsts = YearRecapFirsts(
        first_card_ever=None,
        first_card_year=None,
        first_rating_10=None,
        first_rating_1=None,
        first_country=None,
        first_director=None,
        first_game=None,
        first_youtube=None,
    )
    return activity, archive, taste, people, contrast, top, firsts


def test_payload_version_is_four() -> None:
    assert PAYLOAD_VERSION == 4


def test_build_slides_cover_and_top_list_data() -> None:
    when = dt.datetime(2026, 3, 1, tzinfo=dt.UTC)
    rows = [
        _card_row(card_id=1, rating=10.0, completed_at=when),
        _card_row(card_id=2, rating=10.0, completed_at=when),
        _card_row(card_id=3, rating=8.0, completed_at=when),
    ]
    activity, archive, taste, people, contrast, top, firsts = _minimal_slide_fixtures()
    service = BuildYearRecapService(_session=None)  # type: ignore[arg-type]
    top = service._build_top(rows, rows)

    slides = service._build_slides(
        year=2026,
        is_final=True,
        activity=activity,
        archive=archive,
        taste=taste,
        people=people,
        contrast=contrast,
        top=top,
        firsts=firsts,
        archetype_title='Тест',
        rows=rows,
        year_rows=rows,
    )

    assert all(slide.kind != 'achievements' for slide in slides)

    cover = next(slide for slide in slides if slide.kind == 'cover')
    assert 'mosaic_posters' in cover.data
    assert isinstance(cover.data['mosaic_posters'], list)
    assert len(cover.data['mosaic_posters']) <= 16
    assert cover.data['total_film_cards'] == archive.film_cards

    top_list = next(slide for slide in slides if slide.kind == 'top_list')
    assert top_list.data['perfect_count'] == 2
    assert top_list.data['max_rating'] == 10.0


def test_mosaic_posters_shuffles_after_collection(monkeypatch: pytest.MonkeyPatch) -> None:
    when = dt.datetime(2026, 1, 1, tzinfo=dt.UTC)
    rows = [
        _card_row(
            card_id=i,
            rating=float(10 - i),
            completed_at=when,
            genres=(f'genre-{i}',),
            poster_url=f'https://example.com/p-{i}.jpg',
        )
        for i in range(1, 6)
    ]

    monkeypatch.setattr(
        'services.year_recap.build_year_recap.random.shuffle',
        lambda _lst: None,
    )
    baseline = _mosaic_posters(rows, limit=5)

    monkeypatch.setattr(
        'services.year_recap.build_year_recap.random.shuffle',
        lambda lst: lst.reverse(),
    )
    shuffled = _mosaic_posters(rows, limit=5)

    assert baseline == [
        'https://example.com/p-1.jpg',
        'https://example.com/p-2.jpg',
        'https://example.com/p-3.jpg',
        'https://example.com/p-4.jpg',
        'https://example.com/p-5.jpg',
    ]
    assert shuffled == list(reversed(baseline))


def test_director_twist_line_lists_titles_and_extra() -> None:
    line = _director_twist_line(['Властелин колец', 'Кинг Конг'], 6)
    assert 'С ним ты посмотрел' in line
    assert '«Властелин колец»' in line
    assert '«Кинг Конг»' in line
    assert 'ещё 4' in line


def test_director_twist_line_falls_back_to_count_without_titles() -> None:
    line = _director_twist_line([], 6)
    assert line == 'С ним у тебя 6 фильмов в дневнике.'


def test_first_rating_10_for_slide_skips_same_card_as_first_ever() -> None:
    item = YearRecapFilmItem(
        card_id=42,
        film_id=42,
        catalog_item_id=None,
        title='Monty Python',
        poster_url='https://example.com/p.jpg',
        rating=10.0,
    )
    firsts = YearRecapFirsts(
        first_card_ever=item,
        first_card_year=None,
        first_rating_10=item,
        first_rating_1=None,
        first_country='Великобритания',
        first_director='Терри Гиллиам',
        first_game=None,
        first_youtube=None,
    )
    assert _first_rating_10_for_slide(firsts) is None


def test_build_slides_firsts_omits_duplicate_first_ten() -> None:
    when = dt.datetime(2026, 3, 1, tzinfo=dt.UTC)
    rows = [_card_row(card_id=1, rating=10.0, completed_at=when)]
    activity, archive, taste, people, contrast, top, firsts = _minimal_slide_fixtures()
    service = BuildYearRecapService(_session=None)  # type: ignore[arg-type]
    firsts = service._build_firsts(rows, rows)
    slides = service._build_slides(
        year=2026,
        is_final=True,
        activity=activity,
        archive=archive,
        taste=taste,
        people=people,
        contrast=contrast,
        top=top,
        firsts=firsts,
        archetype_title='Тест',
        rows=rows,
        year_rows=rows,
    )
    firsts_slide = next(slide for slide in slides if slide.kind == 'firsts')
    assert firsts_slide.data['first_rating_10'] is None
    assert firsts_slide.data['first_card_ever'] is not None


def test_build_slides_includes_streak_and_monthly_pace_when_eligible() -> None:
    activity, archive, taste, people, contrast, top, firsts = _minimal_slide_fixtures()
    activity = dataclasses.replace(
        activity,
        cards_year=24,
        active_months=6,
        longest_streak=3,
    )
    service = BuildYearRecapService(_session=None)  # type: ignore[arg-type]
    slides = service._build_slides(
        year=2026,
        is_final=True,
        activity=activity,
        archive=archive,
        taste=taste,
        people=people,
        contrast=contrast,
        top=top,
        firsts=firsts,
        archetype_title='Тест',
        rows=[],
        year_rows=[],
        all_time_streak=5,
        streak_percentile=0.91,
    )
    kinds = [slide.kind for slide in slides]
    assert 'streak' in kinds
    assert 'monthly_pace' in kinds
    streak = next(slide for slide in slides if slide.kind == 'streak')
    assert streak.data['streak_days'] == 5
    assert '91%' in streak.twist or 'Filmony' in streak.twist


def test_build_slides_contrast_and_share_enrich_data() -> None:
    when = dt.datetime(2026, 3, 1, tzinfo=dt.UTC)
    rows = [
        _card_row(
            card_id=1,
            rating=10.0,
            completed_at=when,
            genres=('боевик',),
            kinopoisk_id=358,
            rating_kinopoisk=7.0,
        ),
        _card_row(
            card_id=2,
            rating=6.0,
            completed_at=when,
            genres=('драма',),
            kinopoisk_id=332,
            rating_kinopoisk=8.5,
        ),
    ]
    activity, archive, taste, people, contrast, top, firsts = _minimal_slide_fixtures()
    contrast = dataclasses.replace(
        contrast,
        avg_user_rating=8.0,
        avg_kinopoisk=8.25,
        delta_kinopoisk=-0.25,
    )
    service = BuildYearRecapService(_session=None)  # type: ignore[arg-type]
    slides = service._build_slides(
        year=2026,
        is_final=True,
        activity=activity,
        archive=archive,
        taste=taste,
        people=people,
        contrast=contrast,
        top=top,
        firsts=firsts,
        archetype_title='Тест',
        rows=rows,
        year_rows=rows,
    )
    contrast_slide = next(slide for slide in slides if slide.kind == 'contrast')
    assert contrast_slide.data['spotlight_posters']
    share_slide = next(slide for slide in slides if slide.kind == 'share')
    assert share_slide.data['total_cards'] == archive.total_cards
    assert share_slide.data['country_count'] == archive.country_count
    assert share_slide.data['decade_count'] == archive.decade_count
    assert share_slide.data['mosaic_posters']


def test_streak_twist_mentions_percentile_for_top_streaks() -> None:
    line = _streak_twist_line(14, 0.88)
    assert 'Filmony' in line
    assert '88%' in line


def test_year_activity_heatmap_payload_trims_to_first_active_day() -> None:
    day_a = dt.datetime(2026, 3, 10, 12, 0, tzinfo=dt.UTC)
    day_b = dt.datetime(2026, 3, 11, 12, 0, tzinfo=dt.UTC)
    day_peak = dt.datetime(2026, 3, 11, 14, 0, tzinfo=dt.UTC)
    rows = [
        _card_row(card_id=1, rating=8, completed_at=day_a),
        _card_row(card_id=2, rating=9, completed_at=day_b),
        _card_row(card_id=3, rating=10, completed_at=day_peak),
    ]
    payload = _year_activity_heatmap_payload(2026, rows, now=dt.datetime(2026, 6, 1, tzinfo=dt.UTC))
    assert payload['activity_start'] == '2026-03-10'
    assert payload['activity_end'] == '2026-06-01'
    assert payload['peak_day'] == '2026-03-11'
    days = payload['activity_days']
    assert isinstance(days, list)
    assert len(days) == 2
    assert days[1]['count'] == 2
