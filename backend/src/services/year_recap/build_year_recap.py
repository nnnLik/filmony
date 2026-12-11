"""Builds the year recap payload for one user and year."""

from __future__ import annotations

import bisect
import dataclasses
import datetime as dt
import random
from collections import Counter
from collections.abc import Iterable
from dataclasses import dataclass
from typing import Any, Self
from uuid import UUID

from sqlalchemy import Date, cast, func, select
from sqlalchemy.ext.asyncio import AsyncSession

from const.year_recap_film_music import soundtrack_payload_for_kinopoisk
from models.achievement import Achievement, AchievementKind
from models.card_comment import CardComment
from models.card_tag import CardTag
from models.catalog_item import CatalogItem
from models.feed_post import FeedPost
from models.film import Film
from models.film_actor import FilmActor
from models.game import Game
from models.person import Person
from models.reaction_target_kind import ReactionTargetKind
from models.taste_quiz_enums import TasteQuizSessionStatus
from models.taste_quiz_session import TasteQuizSession
from models.user import User
from models.user_achievement import UserAchievement
from models.user_card import UserCard
from models.user_reaction import UserReaction
from models.year_recap_snapshot import YearRecapSnapshot
from services.year_recap.dto import (
    YearRecapAchievements,
    YearRecapActivity,
    YearRecapArchetypePayload,
    YearRecapArchive,
    YearRecapCommunity,
    YearRecapContrast,
    YearRecapDecadeItem,
    YearRecapDistributionItem,
    YearRecapFilmItem,
    YearRecapFirsts,
    YearRecapFranchiseItem,
    YearRecapMonthBar,
    YearRecapPayload,
    YearRecapPeople,
    YearRecapPersonItem,
    YearRecapSlide,
    YearRecapSocial,
    YearRecapSoundtrackPayload,
    YearRecapTaste,
    YearRecapThemePayload,
    YearRecapTop,
    year_bounds,
)
from services.year_recap.feature_percentiles import FeatureDistribution
from services.year_recap.select_archetype import select_year_recap_archetype

PAYLOAD_VERSION = 4
BURST_DAY_THRESHOLD = 5
NIGHT_START_HOUR = 22
NIGHT_END_HOUR = 5
MIN_COHORT_FOR_PERCENTILES = 50
MIN_YEAR_RECAP_FILMS = 10
TOP_LIMIT = 5
BREAKDOWN_LIMIT = 8

_MONTH_NAMES_RU: tuple[str, ...] = (
    '',
    'январь',
    'февраль',
    'март',
    'апрель',
    'май',
    'июнь',
    'июль',
    'август',
    'сентябрь',
    'октябрь',
    'ноябрь',
    'декабрь',
)


def _month_name_ru(month: int | None) -> str | None:
    if month is None or month < 1 or month > 12:
        return None
    return _MONTH_NAMES_RU[month]


def _films_count_word(n: int) -> str:
    n_abs = abs(n)
    mod10 = n_abs % 10
    mod100 = n_abs % 100
    if 11 <= mod100 <= 14:
        return 'фильмов'
    if mod10 == 1:
        return 'фильм'
    if mod10 in (2, 3, 4):
        return 'фильма'
    return 'фильмов'


def _days_count_word(n: int) -> str:
    n_abs = abs(n)
    mod10 = n_abs % 10
    mod100 = n_abs % 100
    if 11 <= mod100 <= 14:
        return 'дней'
    if mod10 == 1:
        return 'день'
    if mod10 in (2, 3, 4):
        return 'дня'
    return 'дней'


def _first_rating_10_for_slide(firsts: YearRecapFirsts) -> YearRecapFilmItem | None:
    ten = firsts.first_rating_10
    ever = firsts.first_card_ever
    if ten is None:
        return None
    if ever is not None and ten.card_id == ever.card_id:
        return None
    return ten


def _streak_twist_line(streak: int, percentile: float) -> str:
    if streak >= 21:
        base = 'Марафон. Дневник не остывал.'
    elif streak >= 14:
        base = 'Две недели подряд — это уже характер.'
    elif streak >= 7:
        base = 'Неделя подряд — привычка закрепилась.'
    else:
        base = 'Несколько дней подряд — хороший задел.'
    if percentile >= 0.85:
        pct = round(percentile * 100)
        return f'{base} Длиннее, чем у {pct}% зрителей Filmony.'
    if percentile >= 0.55:
        return f'{base} Ты держишься увереннее большинства.'
    return f'{base} Главное — не рвать цепочку.'


def _film_titles_for_director(
    film_rows: list[_CardRow],
    director_id: int,
    *,
    limit: int = 3,
) -> list[str]:
    matches = [row for row in film_rows if row.director_id == director_id]
    matches.sort(key=lambda row: (-row.rating, -row.completed_at.timestamp()))
    titles: list[str] = []
    seen: set[str] = set()
    for row in matches:
        title = row.title.strip()
        if not title or title in seen:
            continue
        seen.add(title)
        titles.append(title)
        if len(titles) >= limit:
            break
    return titles


def _year_activity_heatmap_payload(
    year: int,
    year_rows: list[_CardRow],
    *,
    now: dt.datetime | None = None,
) -> dict[str, object]:
    """Daily rating counts for the archive-day slide (stored in the recap snapshot)."""
    now_utc = _as_utc(now) or dt.datetime.now(dt.UTC)
    year_start, year_end = year_bounds(year)
    last_day_of_year = (year_end - dt.timedelta(days=1)).date()
    range_end = last_day_of_year
    if now_utc.year == year:
        today = now_utc.date()
        if today < last_day_of_year:
            range_end = today

    range_start = year_start.date()
    if year_rows:
        first_active = min(_as_utc(row.created_at).date() for row in year_rows)
        range_start = max(range_start, first_active)

    days: Counter[dt.date] = Counter()
    for row in year_rows:
        created = _as_utc(row.created_at)
        if created is None:
            continue
        day = created.date()
        if range_start <= day <= range_end:
            days[day] += 1

    peak_day: dt.date | None = None
    peak_count = 0
    for day, count in days.items():
        if count > peak_count:
            peak_count = count
            peak_day = day

    activity_days = [
        {'date': day.isoformat(), 'count': count} for day, count in sorted(days.items())
    ]
    return {
        'activity_start': range_start.isoformat(),
        'activity_end': range_end.isoformat(),
        'activity_days': activity_days,
        'peak_day': peak_day.isoformat() if peak_day is not None else None,
    }


def _director_twist_line(titles: list[str], total_cards: int) -> str:
    if total_cards <= 0:
        return 'Ты возвращаешься к тем, кто умеет рассказывать.'
    if not titles:
        return f'С ним у тебя {total_cards} {_films_count_word(total_cards)} в дневнике.'
    quoted = [f'«{title}»' for title in titles[:3]]
    if len(quoted) == 1:
        core = quoted[0]
    elif len(quoted) == 2:
        core = f'{quoted[0]} и {quoted[1]}'
    else:
        core = f'{quoted[0]}, {quoted[1]} и {quoted[2]}'
    shown = min(len(titles), 3)
    extra = total_cards - shown
    if extra > 0:
        return f'С ним ты посмотрел {core} и ещё {extra} {_films_count_word(extra)}.'
    return f'С ним ты посмотрел {core}.'


_SOUNDTRACK_TITLES = {
    'horror': 'Ночной сеанс',
    'romance': 'Тёплый свет',
    'arthouse': 'Тихий кадр',
    'action': 'Погоня',
    'comedy': 'Лёгкий день',
    'drama': 'Долгий взгляд',
    'sci_fi': 'Орбита',
    'archive': 'Плёнка',
    'social': 'Вместе',
    'default': 'Твой год',
}


@dataclass(frozen=True, slots=True)
class _CardRow:
    card_id: int
    film_id: int | None
    catalog_item_id: int | None
    game_id: int | None
    provider: str
    title: str
    poster_url: str | None
    rating: float
    year: int | None
    genres: tuple[str, ...]
    countries: tuple[str, ...]
    director_id: int | None
    director_name: str | None
    franchise_key: str | None
    company: str
    mood_after: str
    created_at: dt.datetime
    completed_at: dt.datetime
    rated_completed_at: dt.datetime | None
    rating_kinopoisk: float | None
    rating_imdb: float | None
    film_length: int | None
    kinopoisk_id: int | None = None


def _as_utc(value: dt.datetime | None) -> dt.datetime | None:
    if value is None:
        return None
    if value.tzinfo is None:
        return value.replace(tzinfo=dt.UTC)
    return value.astimezone(dt.UTC)


def _completion_timestamp():
    return func.coalesce(UserCard.completed_at, UserCard.created_at)


def _to_film_item(row: _CardRow) -> YearRecapFilmItem:
    return YearRecapFilmItem(
        card_id=row.card_id,
        film_id=row.film_id,
        catalog_item_id=row.catalog_item_id,
        title=row.title,
        poster_url=row.poster_url,
        rating=row.rating,
        year=row.year,
        kinopoisk_id=row.kinopoisk_id,
    )


def _catalog_tens(year_film_rows: list[_CardRow]) -> list[_CardRow]:
    """Rating-10 films that have a loop, newest rating first, one row per Kinopoisk id."""
    if not year_film_rows:
        return []
    max_rating = max(row.rating for row in year_film_rows)
    if max_rating < 10:
        return []
    candidates = [row for row in year_film_rows if row.rating == max_rating]
    return _music_candidate_rows(candidates)


def _music_candidate_rows(year_film_rows: list[_CardRow]) -> list[_CardRow]:
    """Rated films with a licensed loop, highest user rating first, one row per Kinopoisk id."""
    if not year_film_rows:
        return []
    rated = [
        row
        for row in year_film_rows
        if row.rating > 0 and row.kinopoisk_id is not None and row.film_id is not None
    ]
    rated.sort(key=_rating_sort_key)
    picked: list[_CardRow] = []
    seen: set[int] = set()
    for row in rated:
        kp = row.kinopoisk_id
        if kp is None or kp in seen:
            continue
        if soundtrack_payload_for_kinopoisk(kp) is None:
            continue
        seen.add(kp)
        picked.append(row)
    return picked


def _take_track(
    rows: list[_CardRow],
    used: set[int],
    *,
    predicate=None,
) -> dict[str, object] | None:
    for row in rows:
        kp = row.kinopoisk_id
        if kp is None or kp in used:
            continue
        if predicate is not None and not predicate(row):
            continue
        payload = soundtrack_payload_for_kinopoisk(kp)
        if payload is None:
            continue
        used.add(kp)
        return payload
    return None


def assign_slide_soundtracks(
    year_film_rows: list[_CardRow],
    *,
    director_kinopoisk_id: int | None,
) -> dict[str, dict[str, object]]:
    """One licensed OST for the whole deck (highest-rated catalogued film for the year)."""
    _ = director_kinopoisk_id
    catalog = _music_candidate_rows(year_film_rows)
    used: set[int] = set()
    assigned: dict[str, dict[str, object]] = {}

    cover = _take_track(catalog, used)
    if cover is None:
        return assigned

    assigned['cover'] = cover
    for kind in ('top_list', 'people', 'archetype', 'contrast', 'share'):
        assigned[kind] = cover
    return assigned


def _rating_sort_key(row: _CardRow) -> tuple[float, float, int]:
    return (-row.rating, -row.completed_at.timestamp(), -row.card_id)


def _contrast_spotlight_posters(rows: list[_CardRow], *, limit: int = 5) -> list[str]:
    """Posters for films whose user rating differs most from Kinopoisk."""
    ranked: list[tuple[float, _CardRow]] = []
    for row in rows:
        if row.film_id is None or not row.poster_url or row.rating_kinopoisk is None:
            continue
        ranked.append((abs(row.rating - row.rating_kinopoisk), row))
    ranked.sort(key=lambda item: (-item[0], -item[1].completed_at.timestamp(), -item[1].card_id))

    urls: list[str] = []
    seen: set[str] = set()
    for _, row in ranked:
        poster = row.poster_url
        if poster is None or poster in seen:
            continue
        seen.add(poster)
        urls.append(poster)
        if len(urls) >= limit:
            break
    return urls


def _mosaic_posters(rows: list[_CardRow], *, limit: int = 8) -> list[str]:
    """Up to ``limit`` unique poster URLs; prefers rated films and genre variety."""
    rated = [row for row in rows if row.film_id is not None and row.poster_url and row.rating > 0]
    rated.sort(key=_rating_sort_key)

    urls: list[str] = []
    seen: set[str] = set()
    used_genres: set[str] = set()

    for row in rated:
        genre = row.genres[0] if row.genres else ''
        if genre in used_genres:
            continue
        used_genres.add(genre)
        poster = row.poster_url
        if poster is None or poster in seen:
            continue
        seen.add(poster)
        urls.append(poster)
        if len(urls) >= limit:
            break

    if len(urls) < limit:
        for row in rated:
            poster = row.poster_url
            if poster is None or poster in seen:
                continue
            seen.add(poster)
            urls.append(poster)
            if len(urls) >= limit:
                break

    if len(urls) < limit:
        for row in rows:
            if row.film_id is None:
                continue
            poster = row.poster_url
            if poster is None or poster in seen:
                continue
            seen.add(poster)
            urls.append(poster)
            if len(urls) >= limit:
                break

    random.shuffle(urls)
    return urls


def _genre_poster_urls(rows: list[_CardRow], genre: str, *, limit: int = 6) -> list[str]:
    film_rows = [
        row for row in rows if row.film_id is not None and row.poster_url and genre in row.genres
    ]
    film_rows.sort(key=_rating_sort_key)
    urls: list[str] = []
    seen: set[str] = set()
    for row in film_rows:
        poster = row.poster_url
        if poster is None or poster in seen:
            continue
        seen.add(poster)
        urls.append(poster)
        if len(urls) >= limit:
            break
    return urls


def _max_consecutive_days(days: set[dt.date]) -> int:
    if not days:
        return 0
    ordered = sorted(days)
    best = current = 1
    for index in range(1, len(ordered)):
        if ordered[index] == ordered[index - 1] + dt.timedelta(days=1):
            current += 1
            best = max(best, current)
        else:
            current = 1
    return best


_STREAK_CHAIN_VISIBLE_LIMIT = 7


def _film_rows_for_streak(rows: list[_CardRow]) -> list[_CardRow]:
    return [
        row
        for row in rows
        if row.film_id is not None and row.rating >= 1 and row.rated_completed_at is not None
    ]


def _streak_diary_day(row: _CardRow) -> dt.date:
    """UTC calendar day from completed_at (matches /api/streaks batch logic)."""
    assert row.rated_completed_at is not None
    return row.rated_completed_at.date()


def _pick_representative_streak_card(day_rows: list[_CardRow]) -> _CardRow:
    return sorted(day_rows, key=lambda row: (row.completed_at, row.card_id))[0]


def _longest_streak_chain(
    rows: list[_CardRow],
) -> tuple[int, list[dict[str, Any]], int]:
    """Longest run of consecutive UTC days with at least one rated film card."""
    by_day: dict[dt.date, list[_CardRow]] = {}
    for row in _film_rows_for_streak(rows):
        day = _streak_diary_day(row)
        by_day.setdefault(day, []).append(row)
    if not by_day:
        return 0, [], 0

    ordered_days = sorted(by_day.keys())
    run_start = 0
    best_start = 0
    best_len = 1
    for index in range(1, len(ordered_days)):
        if ordered_days[index] != ordered_days[index - 1] + dt.timedelta(days=1):
            run_len = index - run_start
            if run_len > best_len:
                best_len = run_len
                best_start = run_start
            run_start = index
    tail_len = len(ordered_days) - run_start
    if tail_len > best_len:
        best_len = tail_len
        best_start = run_start

    streak_days = ordered_days[best_start : best_start + best_len]
    chain_full = []
    for day in streak_days:
        card = _pick_representative_streak_card(by_day[day])
        item = _to_film_item(card)
        chain_full.append(
            {
                **dataclasses.asdict(item),
                'day': day.isoformat(),
            }
        )

    if len(chain_full) <= _STREAK_CHAIN_VISIBLE_LIMIT:
        visible = chain_full
        overflow = 0
    else:
        overflow = len(chain_full) - _STREAK_CHAIN_VISIBLE_LIMIT
        visible = chain_full[-_STREAK_CHAIN_VISIBLE_LIMIT:]

    return best_len, visible, overflow


def _share(part: int, total: int) -> float:
    if total <= 0:
        return 0.0
    return round(part / total, 4)


def _std(values: list[float]) -> float:
    if len(values) < 2:
        return 0.0
    mean = sum(values) / len(values)
    variance = sum((value - mean) ** 2 for value in values) / len(values)
    return round(variance**0.5, 4)


@dataclass
class BuildYearRecapService:
    """Aggregates a user's year activity plus their all-time archive."""

    _session: AsyncSession

    class InvalidYear(Exception):
        pass

    class RecapNotFound(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    @staticmethod
    def rated_films_in_year(year_rows: list[_CardRow]) -> int:
        return sum(1 for row in year_rows if row.film_id is not None and row.rating >= 1)

    @staticmethod
    def _ensure_eligible_year(year_rows: list[_CardRow]) -> None:
        if BuildYearRecapService.rated_films_in_year(year_rows) < MIN_YEAR_RECAP_FILMS:
            raise BuildYearRecapService.RecapNotFound

    async def is_eligible(self, user_id: UUID, *, year: int) -> bool:
        if year < 2000 or year > 2100:
            return False
        rows = await self._load_cards(user_id)
        if not rows:
            return False
        year_start, year_end = year_bounds(year)
        year_rows = [row for row in rows if year_start <= row.created_at < year_end]
        return self.rated_films_in_year(year_rows) >= MIN_YEAR_RECAP_FILMS

    async def select_archetype_for_user(
        self,
        user_id: UUID,
        *,
        year: int,
        reserved_titles: Iterable[str] | None = None,
    ):
        """Features, percentiles, and archetype selection without building the full deck."""
        if year < 2000 or year > 2100:
            raise self.InvalidYear
        rows = await self._load_cards(user_id)
        if not rows:
            raise self.RecapNotFound
        year_start, year_end = year_bounds(year)
        year_rows = [row for row in rows if year_start <= row.created_at < year_end]
        self._ensure_eligible_year(year_rows)
        features = self._build_features(rows, year_rows)
        percentiles = await self._build_percentiles(features, year=year)
        reserved = await self._reserved_archetype_titles(year, exclude_user_id=user_id)
        if reserved_titles is not None:
            reserved = reserved | frozenset(
                title.strip() for title in reserved_titles if title.strip()
            )
        selection = select_year_recap_archetype(
            features,
            percentiles=percentiles,
            user_id=user_id,
            year=year,
            reserved_titles=reserved,
        )
        return features, percentiles, selection

    async def execute(
        self,
        user_id: UUID,
        *,
        year: int,
        is_final: bool | None = None,
        now: dt.datetime | None = None,
    ) -> YearRecapPayload:
        if year < 2000 or year > 2100:
            raise self.InvalidYear

        now = now or dt.datetime.now(dt.UTC)
        year_start, year_end = year_bounds(year)
        db_start = year_start.replace(tzinfo=None)
        db_end = year_end.replace(tzinfo=None)

        rows = await self._load_cards(user_id)
        if not rows:
            raise self.RecapNotFound

        year_rows = [row for row in rows if year_start <= row.created_at < year_end]
        self._ensure_eligible_year(year_rows)
        features = self._build_features(rows, year_rows)
        percentiles = await self._build_percentiles(features, year=year)

        activity = await self._build_activity(user_id, year_rows, db_start, db_end)
        archive = self._build_archive(rows)
        taste = await self._build_taste(user_id, rows)
        people = await self._build_people(user_id, rows)
        contrast = self._build_contrast(rows)
        top = self._build_top(rows, year_rows)
        firsts = self._build_firsts(rows, year_rows)
        achievements = await self._build_achievements(user_id, year_start, year_end)
        social = await self._build_social(user_id)
        community = await self._build_community(year_rows, db_start, db_end)

        reserved_titles = await self._reserved_archetype_titles(year, exclude_user_id=user_id)
        selection = select_year_recap_archetype(
            features,
            percentiles=percentiles,
            user_id=user_id,
            year=year,
            reserved_titles=reserved_titles,
        )
        archetype = YearRecapArchetypePayload(
            id='-'.join(component.key for component in selection.components) or 'omnivore',
            title=selection.title,
            description='Твой год в Filmony.',
            matched_features={
                component.axis: component.value for component in selection.components
            },
        )
        theme = YearRecapThemePayload(
            accent=selection.theme.accent,
            accent_secondary=selection.theme.accent_secondary,
            texture=selection.theme.texture,
            icon=selection.theme.icon,
        )
        soundtrack = YearRecapSoundtrackPayload(
            id=selection.theme.soundtrack_id,
            url=f'/audio/year-recap/{selection.theme.soundtrack_id}.mp3',
            title=_SOUNDTRACK_TITLES.get(
                selection.theme.soundtrack_id,
                _SOUNDTRACK_TITLES['default'],
            ),
            mood=selection.theme.soundtrack_id,
        )

        final = is_final if is_final is not None else now.year > year
        all_time_streak, streak_chain, streak_chain_overflow = _longest_streak_chain(rows)
        streak_percentile, streak_median = await self._all_time_streak_stats(all_time_streak)
        slides = self._build_slides(
            year=year,
            is_final=final,
            activity=activity,
            archive=archive,
            taste=taste,
            people=people,
            contrast=contrast,
            top=top,
            firsts=firsts,
            archetype_title=selection.title,
            archetype_axes=[
                {'axis': component.axis, 'label': component.noun}
                for component in selection.components
            ],
            rows=rows,
            year_rows=year_rows,
            all_time_streak=all_time_streak,
            streak_percentile=streak_percentile,
            streak_median=streak_median,
            streak_chain=streak_chain,
            streak_chain_overflow=streak_chain_overflow,
        )

        return YearRecapPayload(
            user_id=user_id,
            year=year,
            is_final=final,
            generated_at=now,
            payload_version=PAYLOAD_VERSION,
            features=features,
            activity=activity,
            archive=archive,
            taste=taste,
            people=people,
            contrast=contrast,
            top=top,
            firsts=firsts,
            achievements=achievements,
            social=social,
            community=community,
            archetype=archetype,
            theme=theme,
            soundtrack=soundtrack,
            slides=slides,
        )

    async def _reserved_archetype_titles(
        self,
        year: int,
        *,
        exclude_user_id: UUID,
    ) -> frozenset[str]:
        rows = (
            (
                await self._session.execute(
                    select(YearRecapSnapshot.payload).where(
                        YearRecapSnapshot.year == year,
                        YearRecapSnapshot.user_id != exclude_user_id,
                    ),
                )
            )
            .scalars()
            .all()
        )

        titles: set[str] = set()
        for payload in rows:
            if not isinstance(payload, dict):
                continue
            archetype = payload.get('archetype')
            if not isinstance(archetype, dict):
                continue
            title = archetype.get('title')
            if isinstance(title, str) and title.strip() != '':
                titles.add(title.strip())
        return frozenset(titles)

    async def _build_percentiles(
        self,
        features: dict[str, Any],
        *,
        year: int,
    ) -> dict[str, float]:
        """Ranks the user against everyone with cards in the same year.

        Percentiles describe rarity, so common habits (watching alone) do not
        label most users the same way.
        """
        rows = (
            await self._session.execute(
                select(
                    UserCard.user_id,
                    UserCard.created_at,
                    UserCard.company,
                    UserCard.rating,
                    Film.year,
                    Film.franchise_key,
                    CatalogItem.game_id,
                )
                .outerjoin(Film, Film.id == UserCard.film_id)
                .outerjoin(CatalogItem, CatalogItem.id == UserCard.catalog_item_id)
                .where(UserCard.is_planned.is_(False))
            )
        ).all()

        year_start, year_end = year_bounds(year)
        per_user: dict[UUID, list[Any]] = {}
        for row in rows:
            created_at = _as_utc(row.created_at)
            if created_at is None or not (year_start <= created_at < year_end):
                continue
            per_user.setdefault(row.user_id, []).append(row)

        population: list[dict[str, Any]] = []
        for user_rows in per_user.values():
            population.append(self._population_features(user_rows))

        distribution = FeatureDistribution.from_feature_dicts(population)
        return distribution.percentiles_for(features)

    async def _all_time_streak_stats(self, streak: int) -> tuple[float, int]:
        streak_day = cast(func.timezone('UTC', UserCard.completed_at), Date)
        rows = (
            await self._session.execute(
                select(UserCard.user_id, streak_day.label('streak_day'))
                .where(
                    UserCard.is_planned.is_(False),
                    UserCard.rating >= 1,
                    UserCard.film_id.is_not(None),
                    UserCard.completed_at.isnot(None),
                )
                .distinct()
            )
        ).all()
        per_user_days: dict[UUID, set[dt.date]] = {}
        for user_id, streak_day_value in rows:
            if streak_day_value is None:
                continue
            per_user_days.setdefault(user_id, set()).add(streak_day_value)
        distribution = sorted(_max_consecutive_days(days) for days in per_user_days.values())
        if not distribution:
            return 0.0, 0
        rank = bisect.bisect_right(distribution, streak)
        median = distribution[len(distribution) // 2]
        return rank / len(distribution), median

    @staticmethod
    def _population_features(user_rows: list[Any]) -> dict[str, Any]:
        total = len(user_rows)
        if total == 0:
            return {}

        days = Counter(_as_utc(row.created_at).date() for row in user_rows)
        max_day_cards = max(days.values()) if days else 0
        burst_cards = sum(count for count in days.values() if count >= BURST_DAY_THRESHOLD)
        night_cards = sum(
            1
            for row in user_rows
            if _as_utc(row.created_at).hour >= NIGHT_START_HOUR
            or _as_utc(row.created_at).hour < NIGHT_END_HOUR
        )
        weekend_cards = sum(1 for row in user_rows if _as_utc(row.created_at).weekday() >= 5)
        lone_cards = sum(1 for row in user_rows if row.company == 'alone')
        game_cards = sum(1 for row in user_rows if row.game_id is not None)

        ratings = [float(row.rating) for row in user_rows]
        avg_rating = sum(ratings) / len(ratings)
        high_share = sum(1 for r in ratings if r >= 8) / len(ratings)
        low_share = sum(1 for r in ratings if r <= 4) / len(ratings)

        film_years = [int(row.year) for row in user_rows if row.year is not None]
        decades = Counter((value // 10) * 10 for value in film_years)
        decade_top_count = decades.most_common(1)[0][1] if decades else 0
        franchise_counter = Counter(row.franchise_key for row in user_rows if row.franchise_key)

        return {
            'night_share': night_cards / total,
            'weekend_share': weekend_cards / total,
            'max_day_cards': max_day_cards,
            'backfill_share': burst_cards / total,
            'lone_share': lone_cards / total,
            'social_score': 0,
            'generous_score': (min(1.0, max(0.0, (avg_rating - 7.0) / 2.0)) * high_share),
            'low_share': low_share,
            'rating_std': _std(ratings),
            'decade_share': decade_top_count / len(film_years) if film_years else 0.0,
            'decade_count': len(decades),
            'franchise_top_count': max(franchise_counter.values()) if franchise_counter else 0,
            'game_share': game_cards / total,
        }

    async def _load_cards(self, user_id: UUID) -> list[_CardRow]:
        rows = (
            await self._session.execute(
                select(
                    UserCard.id,
                    UserCard.film_id,
                    UserCard.catalog_item_id,
                    UserCard.provider,
                    UserCard.display_title,
                    UserCard.display_cover_url,
                    UserCard.rating,
                    UserCard.company,
                    UserCard.mood_after,
                    UserCard.created_at,
                    _completion_timestamp().label('completed_at'),
                    Film.kinopoisk_id,
                    Film.title,
                    Film.poster_url,
                    Film.year,
                    Film.genres,
                    Film.countries,
                    Film.primary_director_kinopoisk_id,
                    Film.primary_director_name,
                    Film.franchise_key,
                    Film.rating_kinopoisk,
                    Film.rating_imdb,
                    Film.film_length,
                    CatalogItem.game_id,
                )
                .outerjoin(Film, Film.id == UserCard.film_id)
                .outerjoin(CatalogItem, CatalogItem.id == UserCard.catalog_item_id)
                .where(UserCard.user_id == user_id, UserCard.is_planned.is_(False))
                .order_by(UserCard.created_at.asc(), UserCard.id.asc())
            )
        ).all()

        result: list[_CardRow] = []
        for row in rows:
            created_at = _as_utc(row.created_at)
            rated_completed_at = _as_utc(row.completed_at)
            completed_at = rated_completed_at or created_at
            if created_at is None or completed_at is None:
                continue
            title = str(row.title or row.display_title or 'Без названия')
            result.append(
                _CardRow(
                    card_id=int(row.id),
                    film_id=int(row.film_id) if row.film_id is not None else None,
                    catalog_item_id=(
                        int(row.catalog_item_id) if row.catalog_item_id is not None else None
                    ),
                    game_id=int(row.game_id) if row.game_id is not None else None,
                    provider=str(row.provider),
                    title=title,
                    poster_url=row.poster_url or row.display_cover_url,
                    rating=float(row.rating),
                    year=int(row.year) if row.year is not None else None,
                    genres=tuple(str(g).strip() for g in (row.genres or []) if str(g).strip()),
                    countries=tuple(
                        str(c).strip() for c in (row.countries or []) if str(c).strip()
                    ),
                    director_id=(
                        int(row.primary_director_kinopoisk_id)
                        if row.primary_director_kinopoisk_id is not None
                        else None
                    ),
                    director_name=row.primary_director_name,
                    franchise_key=row.franchise_key,
                    company=str(row.company),
                    mood_after=str(row.mood_after),
                    created_at=created_at,
                    completed_at=completed_at,
                    rated_completed_at=rated_completed_at,
                    rating_kinopoisk=(
                        float(row.rating_kinopoisk) if row.rating_kinopoisk is not None else None
                    ),
                    rating_imdb=float(row.rating_imdb) if row.rating_imdb is not None else None,
                    film_length=int(row.film_length) if row.film_length is not None else None,
                    kinopoisk_id=int(row.kinopoisk_id) if row.kinopoisk_id is not None else None,
                )
            )
        return result

    def _build_features(
        self,
        rows: list[_CardRow],
        year_rows: list[_CardRow],
    ) -> dict[str, Any]:
        film_rows = [row for row in rows if row.film_id is not None]
        year_film_rows = [row for row in year_rows if row.film_id is not None]

        total_cards = len(rows)
        film_cards = len(film_rows)
        game_cards = sum(1 for row in rows if row.game_id is not None)
        youtube_cards = sum(1 for row in rows if row.provider == 'youtube')
        manual_cards = sum(
            1
            for row in rows
            if row.film_id is None and row.game_id is None and row.provider != 'youtube'
        )

        genre_counter = Counter(g for row in film_rows for g in row.genres)
        decade_counter = Counter((row.year // 10) * 10 for row in film_rows if row.year)
        country_counter = Counter(c for row in film_rows for c in row.countries)
        director_counter = Counter(row.director_id for row in film_rows if row.director_id)
        franchise_counter = Counter(row.franchise_key for row in film_rows if row.franchise_key)
        company_counter = Counter(row.company for row in rows)
        mood_counter = Counter(row.mood_after for row in rows)

        ratings = [row.rating for row in rows]
        avg_rating = round(sum(ratings) / len(ratings), 2) if ratings else 0.0
        high_share = _share(sum(1 for r in ratings if r >= 8), len(ratings))
        low_share = _share(sum(1 for r in ratings if r <= 4), len(ratings))

        days = Counter(row.created_at.date() for row in year_rows)
        max_day_cards = max(days.values()) if days else 0
        burst_days = sum(1 for count in days.values() if count >= BURST_DAY_THRESHOLD)
        burst_cards = sum(count for count in days.values() if count >= BURST_DAY_THRESHOLD)
        night_cards = sum(
            1
            for row in year_rows
            if row.created_at.hour >= NIGHT_START_HOUR or row.created_at.hour < NIGHT_END_HOUR
        )
        weekend_cards = sum(1 for row in year_rows if row.created_at.weekday() >= 5)

        archive_years = [row.year for row in film_rows if row.year]
        genre_top, genre_top_count = genre_counter.most_common(1)[0] if genre_counter else (None, 0)
        decade_top, decade_top_count = (
            decade_counter.most_common(1)[0] if decade_counter else (None, 0)
        )
        country_top, _ = country_counter.most_common(1)[0] if country_counter else (None, 0)
        company_top, company_top_count = (
            company_counter.most_common(1)[0] if company_counter else (None, 0)
        )
        mood_top, _ = mood_counter.most_common(1)[0] if mood_counter else (None, 0)

        join_rank_percentile = 1.0
        return {
            'total_cards': total_cards,
            'cards_year': len(year_rows),
            'ratings_year': len(year_rows),
            'film_cards': film_cards,
            'game_cards': game_cards,
            'youtube_cards': youtube_cards,
            'manual_cards': manual_cards,
            'film_share': _share(film_cards, total_cards),
            'game_share': _share(game_cards, total_cards),
            'youtube_share': _share(youtube_cards, total_cards),
            'genre_top': genre_top,
            'genre_share': _share(genre_top_count, len(year_film_rows) or film_cards),
            'decade_top': decade_top,
            'decade_share': _share(decade_top_count, len(film_rows)),
            'country_top': country_top,
            'country_count': len(country_counter),
            'decade_count': len(decade_counter),
            'archive_min_year': min(archive_years) if archive_years else None,
            'archive_max_year': max(archive_years) if archive_years else None,
            'director_top_count': max(director_counter.values()) if director_counter else 0,
            'franchise_top_count': max(franchise_counter.values()) if franchise_counter else 0,
            'franchise_share': _share(
                max(franchise_counter.values()) if franchise_counter else 0,
                film_cards,
            ),
            'avg_rating': avg_rating,
            'rating_std': _std(ratings),
            'high_share': high_share,
            'low_share': low_share,
            'mood_top': mood_top,
            'company_top': company_top,
            'company_share': _share(company_top_count, total_cards),
            'lone_share': _share(
                company_counter.get('alone', 0),
                total_cards,
            ),
            'generous_score': (
                min(1.0, max(0.0, (avg_rating - 7.0) / 2.0)) * high_share if ratings else 0.0
            ),
            'max_day_cards': max_day_cards,
            'burst_days': burst_days,
            'backfill_share': _share(burst_cards, len(year_rows)),
            'night_share': _share(night_cards, len(year_rows)),
            'weekend_share': _share(weekend_cards, len(year_rows)),
            'longest_streak': _max_consecutive_days(set(days.keys())),
            'join_rank_percentile': join_rank_percentile,
            'social_score': 0,
            'quiz_knowledge': 0.0,
            'quiz_sessions_year': 0,
            'controversy_count': 0,
        }

    async def _build_activity(
        self,
        user_id: UUID,
        year_rows: list[_CardRow],
        year_start: dt.datetime,
        year_end: dt.datetime,
    ) -> YearRecapActivity:
        comments = await self._count_scalar(
            select(func.count())
            .select_from(CardComment)
            .where(
                CardComment.user_id == user_id,
                CardComment.created_at >= year_start,
                CardComment.created_at < year_end,
            )
        )
        reactions = await self._count_scalar(
            select(func.count())
            .select_from(UserReaction)
            .where(
                UserReaction.user_id == user_id,
                UserReaction.created_at >= year_start,
                UserReaction.created_at < year_end,
            )
        )
        posts = await self._count_scalar(
            select(func.count())
            .select_from(FeedPost)
            .where(
                FeedPost.user_id == user_id,
                FeedPost.created_at >= year_start,
                FeedPost.created_at < year_end,
            )
        )
        quiz_sessions = await self._count_scalar(
            select(func.count())
            .select_from(TasteQuizSession)
            .where(
                TasteQuizSession.guesser_user_id == user_id,
                TasteQuizSession.status == TasteQuizSessionStatus.COMPLETED,
                TasteQuizSession.started_at >= year_start,
                TasteQuizSession.started_at < year_end,
            )
        )

        month_counter = Counter(row.created_at.month for row in year_rows)
        monthly_bars = [
            YearRecapMonthBar(month=month, count=month_counter.get(month, 0))
            for month in range(1, 13)
        ]
        peak_month = month_counter.most_common(1)[0][0] if month_counter else None

        days = Counter(row.created_at.date() for row in year_rows)
        max_day_cards = max(days.values()) if days else 0
        burst_days = sum(1 for count in days.values() if count >= BURST_DAY_THRESHOLD)
        burst_cards = sum(count for count in days.values() if count >= BURST_DAY_THRESHOLD)
        night_cards = sum(
            1
            for row in year_rows
            if row.created_at.hour >= NIGHT_START_HOUR or row.created_at.hour < NIGHT_END_HOUR
        )
        weekend_cards = sum(1 for row in year_rows if row.created_at.weekday() >= 5)

        return YearRecapActivity(
            cards_year=len(year_rows),
            ratings_year=len(year_rows),
            comments_year=comments,
            reactions_year=reactions,
            posts_year=posts,
            coview_year=0,
            quiz_sessions_year=quiz_sessions,
            active_months=len(month_counter),
            monthly_bars=monthly_bars,
            peak_month=peak_month,
            max_day_cards=max_day_cards,
            burst_days=burst_days,
            backfill_share=_share(burst_cards, len(year_rows)),
            night_share=_share(night_cards, len(year_rows)),
            weekend_share=_share(weekend_cards, len(year_rows)),
            longest_streak=_max_consecutive_days(set(days.keys())),
        )

    def _build_archive(self, rows: list[_CardRow]) -> YearRecapArchive:
        film_rows = [row for row in rows if row.film_id is not None]
        years = [row.year for row in film_rows if row.year]
        countries = {c for row in film_rows for c in row.countries}
        decades = {(row.year // 10) * 10 for row in film_rows if row.year}

        dated_films = [row for row in film_rows if row.year is not None]
        oldest = min(dated_films, key=lambda r: r.year) if dated_films else None
        newest = max(dated_films, key=lambda r: r.year) if dated_films else None

        return YearRecapArchive(
            total_cards=len(rows),
            film_cards=len(film_rows),
            game_cards=sum(1 for row in rows if row.game_id is not None),
            youtube_cards=sum(1 for row in rows if row.provider == 'youtube'),
            manual_cards=sum(
                1
                for row in rows
                if row.film_id is None and row.game_id is None and row.provider != 'youtube'
            ),
            archive_min_year=min(years) if years else None,
            archive_max_year=max(years) if years else None,
            decade_count=len(decades),
            country_count=len(countries),
            oldest_film=_to_film_item(oldest) if oldest else None,
            newest_film=_to_film_item(newest) if newest else None,
        )

    async def _build_taste(self, user_id: UUID, rows: list[_CardRow]) -> YearRecapTaste:
        film_rows = [row for row in rows if row.film_id is not None]
        genre_counter = Counter(g for row in film_rows for g in row.genres)
        decade_counter = Counter((row.year // 10) * 10 for row in film_rows if row.year)
        country_counter = Counter(c for row in film_rows for c in row.countries)
        mood_counter = Counter(row.mood_after for row in rows)
        company_counter = Counter(row.company for row in rows)

        tag_rows = (
            await self._session.execute(
                select(CardTag.tag, func.count(CardTag.id))
                .join(UserCard, UserCard.id == CardTag.card_id)
                .where(UserCard.user_id == user_id, UserCard.is_planned.is_(False))
                .group_by(CardTag.tag)
                .order_by(func.count(CardTag.id).desc(), CardTag.tag)
                .limit(BREAKDOWN_LIMIT)
            )
        ).all()

        return YearRecapTaste(
            genre_breakdown=[
                YearRecapDistributionItem(label=label, count=count)
                for label, count in genre_counter.most_common(BREAKDOWN_LIMIT)
            ],
            decade_breakdown=[
                YearRecapDecadeItem(decade_start=decade, label=f'{decade}-е', count=count)
                for decade, count in sorted(decade_counter.items())
            ],
            country_breakdown=[
                YearRecapDistributionItem(label=label, count=count)
                for label, count in country_counter.most_common(BREAKDOWN_LIMIT)
            ],
            tag_breakdown=[
                YearRecapDistributionItem(label=str(tag), count=int(count))
                for tag, count in tag_rows
            ],
            mood_breakdown=[
                YearRecapDistributionItem(label=label, count=count)
                for label, count in mood_counter.most_common(BREAKDOWN_LIMIT)
            ],
            company_breakdown=[
                YearRecapDistributionItem(label=label, count=count)
                for label, count in company_counter.most_common(BREAKDOWN_LIMIT)
            ],
        )

    async def _build_people(self, user_id: UUID, rows: list[_CardRow]) -> YearRecapPeople:
        film_rows = [row for row in rows if row.film_id is not None]
        director_counter: dict[int, tuple[str, int]] = {}
        for row in film_rows:
            if row.director_id is None:
                continue
            name = (row.director_name or '').strip() or f'Режиссёр #{row.director_id}'
            prev_name, prev_count = director_counter.get(row.director_id, (name, 0))
            director_counter[row.director_id] = (prev_name or name, prev_count + 1)

        franchise_counter = Counter(row.franchise_key for row in film_rows if row.franchise_key)

        actor_rows = (
            await self._session.execute(
                select(Person.kinopoisk_id, Person.name, func.count(UserCard.id))
                .select_from(UserCard)
                .join(Film, Film.id == UserCard.film_id)
                .join(FilmActor, FilmActor.film_id == Film.id)
                .join(Person, Person.id == FilmActor.person_id)
                .where(UserCard.user_id == user_id, UserCard.is_planned.is_(False))
                .group_by(Person.kinopoisk_id, Person.name)
                .order_by(func.count(UserCard.id).desc(), Person.name)
                .limit(BREAKDOWN_LIMIT)
            )
        ).all()

        director_ids = list(director_counter.keys())
        director_posters: dict[int, str | None] = {}
        if director_ids:
            poster_rows = (
                await self._session.execute(
                    select(Person.kinopoisk_id, Person.poster_url).where(
                        Person.kinopoisk_id.in_(director_ids)
                    )
                )
            ).all()
            director_posters = {
                int(kinopoisk_id): poster_url for kinopoisk_id, poster_url in poster_rows
            }

        return YearRecapPeople(
            director_breakdown=[
                YearRecapPersonItem(
                    kinopoisk_id=director_id,
                    label=name,
                    count=count,
                    poster_url=director_posters.get(director_id),
                )
                for director_id, (name, count) in sorted(
                    director_counter.items(),
                    key=lambda item: (-item[1][1], item[1][0]),
                )[:BREAKDOWN_LIMIT]
            ],
            actor_breakdown=[
                YearRecapPersonItem(kinopoisk_id=int(kp_id), label=str(name), count=int(count))
                for kp_id, name, count in actor_rows
            ],
            franchise_breakdown=[
                YearRecapFranchiseItem(franchise_key=key, label=key, count=count)
                for key, count in franchise_counter.most_common(BREAKDOWN_LIMIT)
            ],
        )

    def _build_contrast(self, rows: list[_CardRow]) -> YearRecapContrast:
        ratings = [row.rating for row in rows]
        avg_user = round(sum(ratings) / len(ratings), 2) if ratings else 0.0

        kp_values = [row.rating_kinopoisk for row in rows if row.rating_kinopoisk is not None]
        imdb_values = [row.rating_imdb for row in rows if row.rating_imdb is not None]
        avg_kp = round(sum(kp_values) / len(kp_values), 2) if kp_values else None
        avg_imdb = round(sum(imdb_values) / len(imdb_values), 2) if imdb_values else None

        gaps = [
            (row, row.rating - row.rating_kinopoisk)
            for row in rows
            if row.rating_kinopoisk is not None
        ]
        underrated = max(gaps, key=lambda item: item[1])[0] if gaps else None
        overrated = min(gaps, key=lambda item: item[1])[0] if gaps else None

        return YearRecapContrast(
            avg_user_rating=avg_user,
            avg_kinopoisk=avg_kp,
            avg_imdb=avg_imdb,
            delta_kinopoisk=round(avg_user - avg_kp, 2) if avg_kp is not None else None,
            delta_imdb=round(avg_user - avg_imdb, 2) if avg_imdb is not None else None,
            most_underrated=_to_film_item(underrated) if underrated else None,
            most_overrated=_to_film_item(overrated) if overrated else None,
        )

    def _build_top(self, rows: list[_CardRow], year_rows: list[_CardRow]) -> YearRecapTop:
        def by_rating(items: list[_CardRow]) -> list[YearRecapFilmItem]:
            ordered = sorted(items, key=_rating_sort_key)
            return [_to_film_item(row) for row in ordered[:TOP_LIMIT]]

        return YearRecapTop(
            top_films_year=by_rating([row for row in year_rows if row.film_id is not None]),
            top_films_all_time=by_rating([row for row in rows if row.film_id is not None]),
            top_games=by_rating([row for row in rows if row.game_id is not None]),
            top_youtube=by_rating([row for row in rows if row.provider == 'youtube']),
        )

    def _build_firsts(
        self,
        rows: list[_CardRow],
        year_rows: list[_CardRow],
    ) -> YearRecapFirsts:
        ordered = sorted(rows, key=lambda row: (row.created_at, row.card_id))
        first_ever = ordered[0] if ordered else None
        first_year = (
            sorted(year_rows, key=lambda row: (row.created_at, row.card_id))[0]
            if year_rows
            else None
        )
        first_10 = next((row for row in ordered if row.rating >= 10), None)
        first_1 = next((row for row in ordered if row.rating <= 1), None)
        first_country = next((row.countries[0] for row in ordered if row.countries), None)
        first_director = next(
            (row.director_name for row in ordered if row.director_name),
            None,
        )
        first_game = next((row for row in ordered if row.game_id is not None), None)
        first_youtube = next((row for row in ordered if row.provider == 'youtube'), None)

        return YearRecapFirsts(
            first_card_ever=_to_film_item(first_ever) if first_ever else None,
            first_card_year=_to_film_item(first_year) if first_year else None,
            first_rating_10=_to_film_item(first_10) if first_10 else None,
            first_rating_1=_to_film_item(first_1) if first_1 else None,
            first_country=first_country,
            first_director=first_director,
            first_game=_to_film_item(first_game) if first_game else None,
            first_youtube=_to_film_item(first_youtube) if first_youtube else None,
        )

    async def _build_achievements(
        self,
        user_id: UUID,
        year_start: dt.datetime,
        year_end: dt.datetime,
    ) -> YearRecapAchievements:
        from services.gamification.compute_passport_stamps import ComputePassportStampsService

        marathon_rows = (
            await self._session.execute(
                select(
                    Achievement.slug,
                    Achievement.title,
                    UserAchievement.unlock_context,
                    UserAchievement.unlocked_at,
                )
                .select_from(UserAchievement)
                .join(Achievement, Achievement.id == UserAchievement.achievement_id)
                .where(
                    UserAchievement.user_id == user_id,
                    Achievement.kind == AchievementKind.marathon,
                    UserAchievement.unlocked_at >= year_start,
                    UserAchievement.unlocked_at < year_end,
                )
                .order_by(UserAchievement.unlocked_at.asc())
            )
        ).all()
        marathon_items = [
            {
                'kind': 'marathon',
                'key': str(slug),
                'label': str(title),
                'count': 0,
                'unlocked_at': _as_utc(unlocked_at).isoformat(),
            }
            for slug, title, _context, unlocked_at in marathon_rows
        ]

        stamps_result = await ComputePassportStampsService.build(self._session).execute(user_id)
        stamp_items = [
            {
                'stamp_id': stamp.stamp_id,
                'title': stamp.title,
                'unlocked_at': _as_utc(stamp.unlocked_at).isoformat(),
            }
            for stamp in stamps_result.stamps
            if stamp.unlocked
            and stamp.unlocked_at is not None
            and year_start <= _as_utc(stamp.unlocked_at) < year_end
        ]

        return YearRecapAchievements(
            marathons=marathon_items,
            collections=[],
            achievements=[],
            stamps=stamp_items,
            rarest_achievement=None,
        )

    async def _build_social(
        self,
        user_id: UUID,
    ) -> YearRecapSocial:
        del user_id
        return YearRecapSocial(
            taste_match_top=[],
            quiz_knowledge=None,
            controversy=None,
            top_companion=None,
        )

    async def _build_community(
        self,
        year_rows: list[_CardRow],
        year_start: dt.datetime,
        year_end: dt.datetime,
    ) -> YearRecapCommunity:
        film_ids = [row.film_id for row in year_rows if row.film_id is not None]
        if not film_ids:
            return YearRecapCommunity(
                most_added_film_year=None,
                highest_rated_film_year=None,
                community_avg_rating=None,
                percentiles={},
            )

        rows = (
            await self._session.execute(
                select(
                    Film.id,
                    Film.title,
                    func.count(UserCard.id).label('added'),
                    func.avg(UserCard.rating).label('avg_rating'),
                )
                .join(UserCard, UserCard.film_id == Film.id)
                .where(
                    UserCard.is_planned.is_(False),
                    UserCard.created_at >= year_start,
                    UserCard.created_at < year_end,
                )
                .group_by(Film.id, Film.title)
                .having(func.count(UserCard.id) >= 3)
            )
        ).all()
        if not rows:
            return YearRecapCommunity(
                most_added_film_year=None,
                highest_rated_film_year=None,
                community_avg_rating=None,
                percentiles={},
            )

        most_added = max(rows, key=lambda row: (int(row.added), -int(row.id)))
        highest = max(rows, key=lambda row: (float(row.avg_rating), -int(row.id)))
        community_avg = round(sum(float(row.avg_rating) for row in rows) / len(rows), 2)

        return YearRecapCommunity(
            most_added_film_year={
                'film_id': int(most_added.id),
                'title': str(most_added.title),
                'count': int(most_added.added),
            },
            highest_rated_film_year={
                'film_id': int(highest.id),
                'title': str(highest.title),
                'avg_rating': round(float(highest.avg_rating), 2),
            },
            community_avg_rating=community_avg,
            percentiles={},
        )

    async def _count_scalar(self, stmt) -> int:
        return int((await self._session.execute(stmt)).scalar_one() or 0)

    def _build_slides(
        self,
        *,
        year: int,
        is_final: bool,
        activity: YearRecapActivity,
        archive: YearRecapArchive,
        taste: YearRecapTaste,
        people: YearRecapPeople,
        contrast: YearRecapContrast,
        top: YearRecapTop,
        firsts: YearRecapFirsts,
        archetype_title: str,
        rows: list[_CardRow],
        year_rows: list[_CardRow],
        archetype_axes: list[dict[str, str]] | None = None,
        all_time_streak: int = 0,
        streak_percentile: float = 0.0,
        streak_median: int = 0,
        streak_chain: list[dict[str, Any]] | None = None,
        streak_chain_overflow: int = 0,
    ) -> list[YearRecapSlide]:
        slides: list[YearRecapSlide] = []
        all_film_rows = [row for row in rows if row.film_id is not None]
        year_film_rows = [row for row in year_rows if row.film_id is not None]
        cover_mosaic = _mosaic_posters(all_film_rows, limit=16)
        director_kp = (
            people.director_breakdown[0].kinopoisk_id if people.director_breakdown else None
        )
        slide_music = assign_slide_soundtracks(
            year_film_rows,
            director_kinopoisk_id=director_kp,
        )

        def _data(kind: str, payload: dict) -> dict:
            track = slide_music.get(kind) or slide_music.get('cover')
            if track is None:
                return payload
            return {**payload, 'soundtrack': track}

        slides.append(
            YearRecapSlide(
                kind='cover',
                eyebrow=f'FILMONY · {year}',
                big_value=str(archive.total_cards),
                headline='карточек в твоём дневнике',
                twist='Первый год. Ты собрал не список — ты собрал историю.',
                data=_data(
                    'cover',
                    {
                        'is_final': is_final,
                        'mosaic_posters': cover_mosaic,
                        'total_film_cards': archive.film_cards,
                    },
                ),
            )
        )

        slides.append(
            YearRecapSlide(
                kind='hero_number',
                eyebrow=f'ТВОЙ {year}',
                big_value=str(activity.cards_year),
                headline=f'карточек в {year}',
                twist=(
                    f'Самый активный месяц — {activity.peak_month} ({_month_name_ru(activity.peak_month)}).'
                    if activity.peak_month is not None
                    and _month_name_ru(activity.peak_month) is not None
                    else 'Год только начинается.'
                ),
                data={
                    'monthly_bars': [dataclasses.asdict(bar) for bar in activity.monthly_bars],
                    'peak_month': activity.peak_month,
                },
            )
        )

        if all_time_streak >= 2:
            slides.append(
                YearRecapSlide(
                    kind='streak',
                    eyebrow='СЕРИЯ',
                    big_value=str(all_time_streak),
                    headline=f'{_days_count_word(all_time_streak)} подряд с карточками',
                    twist=_streak_twist_line(all_time_streak, streak_percentile),
                    data={
                        'streak_days': all_time_streak,
                        'streak_percentile': round(streak_percentile, 4),
                        'streak_median': streak_median,
                        'streak_chain': streak_chain or [],
                        'streak_chain_overflow': streak_chain_overflow,
                        'year_streak': activity.longest_streak,
                    },
                )
            )

        if activity.active_months > 0:
            monthly_avg = activity.cards_year / activity.active_months
            if monthly_avg > 1.0:
                avg_label = f'{monthly_avg:.1f}'.replace('.', ',')
                slides.append(
                    YearRecapSlide(
                        kind='monthly_pace',
                        eyebrow='ТЕМП',
                        big_value=avg_label,
                        headline='карточек в среднем за активный месяц',
                        twist=(
                            f'За {year} ты отмечал карточки в {activity.active_months} '
                            f'из 12 месяцев — ровный темп.'
                        ),
                        data={
                            'avg_per_month': round(monthly_avg, 2),
                            'active_months': activity.active_months,
                            'cards_year': activity.cards_year,
                            'monthly_bars': [
                                dataclasses.asdict(bar) for bar in activity.monthly_bars
                            ],
                            'peak_month': activity.peak_month,
                        },
                    )
                )

        if activity.max_day_cards >= BURST_DAY_THRESHOLD:
            heatmap = _year_activity_heatmap_payload(year, year_rows)
            slides.append(
                YearRecapSlide(
                    kind='archive_days',
                    eyebrow='ДЕНЬ АРХИВА',
                    big_value=str(activity.max_day_cards),
                    headline='карточек за один день',
                    twist='Это не просмотры. Это реставрация архива — и это тоже часть твоего года.',
                    data={
                        'burst_days': activity.burst_days,
                        'backfill_share': activity.backfill_share,
                        **heatmap,
                    },
                )
            )

        if archive.archive_min_year is not None and archive.archive_max_year is not None:
            slides.append(
                YearRecapSlide(
                    kind='timeline',
                    eyebrow='ХРОНОЛОГИЯ',
                    big_value=f'{archive.archive_min_year}–{archive.archive_max_year}',
                    headline=f'{archive.decade_count} десятилетий, {archive.country_count} стран',
                    twist='Ты собрал не список, а историю.',
                    data={
                        'oldest': dataclasses.asdict(archive.oldest_film)
                        if archive.oldest_film
                        else None,
                        'newest': dataclasses.asdict(archive.newest_film)
                        if archive.newest_film
                        else None,
                        'mosaic_posters': _mosaic_posters(all_film_rows, limit=8),
                    },
                )
            )

        if taste.genre_breakdown:
            top_genre = taste.genre_breakdown[0]
            slides.append(
                YearRecapSlide(
                    kind='donut',
                    eyebrow='ТВОЙ ЖАНР',
                    big_value=str(top_genre.count),
                    headline=f'{top_genre.label}',
                    twist='Твой вкус — это не случайность.',
                    data={
                        'genres': [dataclasses.asdict(item) for item in taste.genre_breakdown],
                        'decades': [dataclasses.asdict(item) for item in taste.decade_breakdown],
                        'countries': [dataclasses.asdict(item) for item in taste.country_breakdown],
                        'genre_posters': _genre_poster_urls(
                            all_film_rows,
                            top_genre.label,
                            limit=6,
                        ),
                    },
                )
            )

        if people.director_breakdown or people.actor_breakdown:
            top_director = people.director_breakdown[0] if people.director_breakdown else None
            top_actor = people.actor_breakdown[0] if people.actor_breakdown else None
            director_films: list[str] = []
            twist_line = 'Ты возвращаешься к тем, кто умеет рассказывать.'
            if top_director is not None:
                director_films = _film_titles_for_director(
                    all_film_rows,
                    top_director.kinopoisk_id,
                )
                twist_line = _director_twist_line(director_films, top_director.count)
            elif top_actor is not None:
                twist_line = f'С ним у тебя {top_actor.count} {_films_count_word(top_actor.count)} в дневнике.'
            slides.append(
                YearRecapSlide(
                    kind='people',
                    eyebrow='ТВОЙ РЕЖИССЁР' if top_director is not None else 'ТВОЙ АКТЁР',
                    big_value=(
                        top_director.label
                        if top_director is not None
                        else top_actor.label
                        if top_actor is not None
                        else ''
                    ),
                    headline=('любимый режиссёр' if top_director is not None else 'любимый актёр'),
                    twist=twist_line,
                    data=_data(
                        'people',
                        {
                            'directors': [
                                dataclasses.asdict(item) for item in people.director_breakdown
                            ],
                            'actors': [dataclasses.asdict(item) for item in people.actor_breakdown],
                            'franchises': [
                                dataclasses.asdict(item) for item in people.franchise_breakdown
                            ],
                            'director_films': director_films,
                            'hero_director_poster_url': (
                                top_director.poster_url if top_director is not None else None
                            ),
                        },
                    ),
                )
            )

        if contrast.delta_kinopoisk is not None:
            direction = 'щедрее' if contrast.delta_kinopoisk >= 0 else 'строже'
            slides.append(
                YearRecapSlide(
                    kind='contrast',
                    eyebrow='ТЫ НЕ КАК ВСЕ',
                    big_value=f'{contrast.delta_kinopoisk:+.1f}',
                    headline=f'ты {direction} Кинопоиска',
                    twist='Ты знаешь что-то, чего не знает Кинопоиск.',
                    data=_data(
                        'contrast',
                        {
                            'avg_user': contrast.avg_user_rating,
                            'avg_kinopoisk': contrast.avg_kinopoisk,
                            'avg_imdb': contrast.avg_imdb,
                            'spotlight_posters': _contrast_spotlight_posters(year_film_rows),
                        },
                    ),
                )
            )

        if top.top_films_year and year_film_rows:
            max_rating = max(row.rating for row in year_film_rows)
            perfect_count = sum(1 for row in year_film_rows if row.rating == max_rating)
            rating_label = (
                str(int(max_rating)) if max_rating == int(max_rating) else str(max_rating)
            )
            mod100 = perfect_count % 100
            mod10 = perfect_count % 10
            if 11 <= mod100 <= 14:
                film_word = 'фильмов'
            elif mod10 == 1:
                film_word = 'фильм'
            elif 2 <= mod10 <= 4:
                film_word = 'фильма'
            else:
                film_word = 'фильмов'
            slides.append(
                YearRecapSlide(
                    kind='top_list',
                    eyebrow='ТВОИ ДЕСЯТКИ',
                    big_value=str(perfect_count),
                    headline=f'{film_word} с оценкой {rating_label} за {year}',
                    twist='',
                    data=_data(
                        'top_list',
                        {
                            'items': [dataclasses.asdict(item) for item in top.top_films_year],
                            'perfect_count': perfect_count,
                            'max_rating': max_rating,
                        },
                    ),
                )
            )

        first_ten_slide = _first_rating_10_for_slide(firsts)
        slides.append(
            YearRecapSlide(
                kind='firsts',
                eyebrow='ПЕРВЫЙ РАЗ',
                big_value=str(archive.total_cards),
                headline='карточек — с этого начался твой дневник',
                twist='Дальше — больше.',
                data={
                    'first_card_ever': (
                        dataclasses.asdict(firsts.first_card_ever)
                        if firsts.first_card_ever
                        else None
                    ),
                    'first_rating_10': (
                        dataclasses.asdict(first_ten_slide) if first_ten_slide else None
                    ),
                    'first_country': firsts.first_country,
                    'first_director': firsts.first_director,
                },
            )
        )

        if archive.game_cards or archive.youtube_cards or archive.manual_cards:
            slides.append(
                YearRecapSlide(
                    kind='media_mix',
                    eyebrow='НЕ ТОЛЬКО КИНО',
                    big_value=str(archive.game_cards + archive.youtube_cards),
                    headline='игр и видео',
                    twist='Ты не ограничиваешь себя форматом.',
                    data={
                        'games': archive.game_cards,
                        'youtube': archive.youtube_cards,
                        'manual': archive.manual_cards,
                    },
                )
            )

        slides.append(
            YearRecapSlide(
                kind='archetype',
                eyebrow='ТВОЙ АРХЕТИП',
                big_value=archetype_title,
                headline='Это ты в этом году.',
                twist='Это твой год в Filmony.',
                data=_data('archetype', {'axes': archetype_axes or []}),
            )
        )

        slides.append(
            YearRecapSlide(
                kind='share',
                eyebrow=f'ИТОГИ {year}',
                big_value=f'{archive.total_cards} / {archive.country_count} / {archive.decade_count}',
                headline='карточек / стран / десятилетий',
                twist='Твой год в Filmony. Начни новый — с очередной карточки.',
                data=_data(
                    'share',
                    {
                        'total_cards': archive.total_cards,
                        'country_count': archive.country_count,
                        'decade_count': archive.decade_count,
                        'mosaic_posters': _mosaic_posters(all_film_rows, limit=8),
                    },
                ),
            )
        )

        return slides
