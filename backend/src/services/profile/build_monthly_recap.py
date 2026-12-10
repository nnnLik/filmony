from __future__ import annotations

import datetime as dt
from collections import Counter
from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import desc, func, select
from sqlalchemy.ext.asyncio import AsyncSession

from models.achievement import Achievement, AchievementKind
from models.collection import Collection
from models.collection_film import CollectionFilm
from models.film import Film
from models.film_actor import FilmActor
from models.person import Person
from models.user_achievement import UserAchievement
from models.user_card import UserCard
from services.franchises.franchise_label import resolve_franchise_label
from services.gamification.compute_passport_stamps import ComputePassportStampsService
from services.streaks.batch_user_rating_streaks import BatchUserRatingStreaksService

_RU_MONTHS = (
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


def _completion_timestamp():
    return func.coalesce(UserCard.completed_at, UserCard.created_at)


def _month_bounds(year: int, month: int) -> tuple[dt.datetime, dt.datetime]:
    start = dt.datetime(year, month, 1, tzinfo=dt.UTC)
    if month == 12:
        end = dt.datetime(year + 1, 1, 1, tzinfo=dt.UTC)
    else:
        end = dt.datetime(year, month + 1, 1, tzinfo=dt.UTC)
    return start, end


def previous_complete_month(
    *,
    now: dt.datetime | None = None,
) -> tuple[int, int]:
    """Returns the calendar month immediately before ``now`` (UTC)."""
    if now is None:
        now = dt.datetime.now(tz=dt.UTC)
    first_of_current = dt.datetime(now.year, now.month, 1, tzinfo=dt.UTC)
    last_month_end = first_of_current - dt.timedelta(days=1)
    return last_month_end.year, last_month_end.month


def month_period_key(*, year: int, month: int) -> str:
    return f'{year}-{month:02d}'


def _previous_calendar_month(year: int, month: int) -> tuple[int, int]:
    if month == 1:
        return year - 1, 12
    return year, month - 1


def _max_consecutive_days_in_window(
    active_days: set[dt.date],
    *,
    window_start: dt.date,
    window_end_exclusive: dt.date,
) -> int:
    days_in_window = sorted(
        day for day in active_days if window_start <= day < window_end_exclusive
    )
    if not days_in_window:
        return 0
    best = 1
    current = 1
    for index in range(1, len(days_in_window)):
        if days_in_window[index] == days_in_window[index - 1] + dt.timedelta(days=1):
            current += 1
            best = max(best, current)
        else:
            current = 1
    return best


@dataclass(frozen=True, slots=True)
class MonthlyRecapFilmItem:
    card_id: int
    film_id: int | None
    catalog_item_id: int | None
    title: str
    poster_url: str | None
    rating: float


@dataclass(frozen=True, slots=True)
class MonthlyRecapStampItem:
    stamp_id: str
    title: str
    unlocked_at: dt.datetime


@dataclass(frozen=True, slots=True)
class MonthlyRecapMarathonItem:
    kind: str
    key: str
    label: str
    unlocked_at: dt.datetime


@dataclass(frozen=True, slots=True)
class MonthlyRecapDistributionItem:
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapDecadeItem:
    decade_start: int
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapDirectorItem:
    kinopoisk_id: int
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapFranchiseItem:
    franchise_key: str
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapActorItem:
    kinopoisk_id: int
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapCollectionDeltaItem:
    collection_slug: str
    title: str
    films_rated_in_period: int


@dataclass(frozen=True, slots=True)
class MonthlyRecapAchievementItem:
    slug: str
    title: str
    rarity_percent: float | None


@dataclass(frozen=True, slots=True)
class MonthlyRecap:
    user_id: UUID
    year: int
    month: int
    month_label: str
    total_rated: int
    average_rating: float
    top_films: list[MonthlyRecapFilmItem]
    new_stamps: list[MonthlyRecapStampItem]
    marathons_unlocked: list[MonthlyRecapMarathonItem]
    peak_activity_date: dt.date | None
    peak_activity_count: int
    genre_of_month: str | None
    genre_of_month_count: int
    top_director_name: str | None
    top_director_count: int
    top_director_kinopoisk_id: int | None
    top_country: str | None
    top_country_count: int
    new_countries_count: int
    genre_breakdown: list[MonthlyRecapDistributionItem]
    decade_breakdown: list[MonthlyRecapDecadeItem]
    director_breakdown: list[MonthlyRecapDirectorItem]
    franchise_breakdown: list[MonthlyRecapFranchiseItem]
    top_actor_kinopoisk_id: int | None
    top_actor_name: str | None
    top_actor_count: int
    actor_breakdown: list[MonthlyRecapActorItem]
    collection_deltas: list[MonthlyRecapCollectionDeltaItem]
    achievements_unlocked: list[MonthlyRecapAchievementItem]
    streak_current: int
    streak_best_in_period: int
    vs_previous_total_rated: int | None
    vs_previous_average_rating: float | None
    dominant_mood_after: str | None
    dominant_company: str | None
    fun_facts: list[str]


@dataclass
class BuildMonthlyRecapService:
    """Aggregates a user's rated-card activity and gamification unlocks for one UTC calendar month."""

    _session: AsyncSession

    class InvalidMonth(Exception):
        pass

    class RecapNotFound(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID, *, year: int, month: int) -> MonthlyRecap:
        if month < 1 or month > 12:
            raise self.InvalidMonth
        if year < 2000 or year > 2100:
            raise self.InvalidMonth

        month_start, month_end = _month_bounds(year, month)
        rows = (
            await self._session.execute(
                select(
                    UserCard.id,
                    UserCard.film_id,
                    UserCard.catalog_item_id,
                    UserCard.rating,
                    UserCard.display_title,
                    UserCard.display_cover_url,
                    UserCard.company,
                    UserCard.mood_after,
                    _completion_timestamp().label('completed_at'),
                    Film.title,
                    Film.poster_url,
                    Film.genres,
                    Film.countries,
                    Film.year,
                    Film.primary_director_kinopoisk_id,
                    Film.primary_director_name,
                    Film.franchise_key,
                )
                .outerjoin(Film, Film.id == UserCard.film_id)
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    _completion_timestamp() >= month_start,
                    _completion_timestamp() < month_end,
                )
            )
        ).all()

        if not rows:
            raise self.RecapNotFound

        films: list[MonthlyRecapFilmItem] = []
        rating_sum = 0.0
        activity_by_day: Counter[dt.date] = Counter()
        genre_counter: Counter[str] = Counter()
        director_counter: dict[int, tuple[str, int]] = {}
        franchise_counter: Counter[str] = Counter()
        country_counter: Counter[str] = Counter()
        decade_counter: Counter[int] = Counter()
        mood_after_counter: Counter[str] = Counter()
        company_counter: Counter[str] = Counter()
        month_countries: set[str] = set()

        for row in rows:
            rating_value = float(row.rating)
            rating_sum += rating_value
            completed_at = row.completed_at
            if completed_at is not None:
                if completed_at.tzinfo is None:
                    completed_at = completed_at.replace(tzinfo=dt.UTC)
                activity_by_day[completed_at.date()] += 1

            title = row.title or row.display_title or 'Без названия'
            films.append(
                MonthlyRecapFilmItem(
                    card_id=int(row.id),
                    film_id=int(row.film_id) if row.film_id is not None else None,
                    catalog_item_id=int(row.catalog_item_id)
                    if row.catalog_item_id is not None
                    else None,
                    title=str(title),
                    poster_url=row.poster_url or row.display_cover_url,
                    rating=rating_value,
                )
            )

            if row.genres:
                for genre in row.genres:
                    if isinstance(genre, str) and genre.strip():
                        genre_counter[genre.strip()] += 1

            if row.primary_director_kinopoisk_id is not None:
                director_id = int(row.primary_director_kinopoisk_id)
                director_name = (
                    str(row.primary_director_name or '').strip() or f'Режиссёр #{director_id}'
                )
                existing_name, existing_count = director_counter.get(
                    director_id, (director_name, 0)
                )
                director_counter[director_id] = (
                    existing_name or director_name,
                    existing_count + 1,
                )

            if row.franchise_key:
                franchise_key = str(row.franchise_key).strip()
                if franchise_key:
                    franchise_counter[franchise_key] += 1

            if row.countries:
                for country in row.countries:
                    if isinstance(country, str) and country.strip():
                        label = country.strip()
                        country_counter[label] += 1
                        month_countries.add(label)

            if row.year is not None:
                decade_start = (int(row.year) // 10) * 10
                decade_counter[decade_start] += 1

            if row.mood_after:
                mood_label = str(row.mood_after).strip()
                if mood_label:
                    mood_after_counter[mood_label] += 1
            if row.company:
                company_label = str(row.company).strip()
                if company_label:
                    company_counter[company_label] += 1

        total_rated = len(films)
        average_rating = round(rating_sum / total_rated, 1) if total_rated else 0.0
        top_films = sorted(films, key=lambda item: (-item.rating, -item.card_id))[:3]

        peak_activity_date: dt.date | None = None
        peak_activity_count = 0
        if activity_by_day:
            peak_activity_date, peak_activity_count = activity_by_day.most_common(1)[0]

        genre_of_month: str | None = None
        genre_of_month_count = 0
        if genre_counter:
            genre_of_month, genre_of_month_count = genre_counter.most_common(1)[0]

        top_director_name: str | None = None
        top_director_count = 0
        top_director_kinopoisk_id: int | None = None
        if director_counter:
            top_director_kinopoisk_id, (top_director_name, top_director_count) = max(
                director_counter.items(),
                key=lambda item: (item[1][1], item[1][0]),
            )

        top_country: str | None = None
        top_country_count = 0
        if country_counter:
            top_country, top_country_count = country_counter.most_common(1)[0]

        new_countries_count = await self._count_new_countries_in_month(
            user_id=user_id,
            month_start=month_start,
            month_countries=month_countries,
        )

        genre_breakdown = [
            MonthlyRecapDistributionItem(label=genre, count=count)
            for genre, count in genre_counter.most_common(5)
        ]
        decade_breakdown = [
            MonthlyRecapDecadeItem(
                decade_start=decade_start,
                label=f'{decade_start}-е',
                count=count,
            )
            for decade_start, count in sorted(
                decade_counter.items(),
                key=lambda item: item[0],
            )
        ]
        director_breakdown = [
            MonthlyRecapDirectorItem(
                kinopoisk_id=kinopoisk_id,
                label=name,
                count=count,
            )
            for kinopoisk_id, (name, count) in sorted(
                director_counter.items(),
                key=lambda item: (-item[1][1], item[1][0]),
            )[:5]
        ]
        franchise_breakdown: list[MonthlyRecapFranchiseItem] = []
        for franchise_key, count in franchise_counter.most_common(5):
            franchise_breakdown.append(
                MonthlyRecapFranchiseItem(
                    franchise_key=franchise_key,
                    label=await resolve_franchise_label(self._session, franchise_key),
                    count=count,
                )
            )

        new_stamps = await self._stamps_unlocked_in_window(
            user_id=user_id,
            window_start=month_start,
            window_end=month_end,
        )
        marathons_unlocked = await self._marathons_unlocked_in_window(
            user_id=user_id,
            window_start=month_start,
            window_end=month_end,
        )

        actor_breakdown = await self._actor_breakdown_in_window(
            user_id=user_id,
            window_start=month_start,
            window_end=month_end,
        )
        top_actor_kinopoisk_id: int | None = None
        top_actor_name: str | None = None
        top_actor_count = 0
        if actor_breakdown:
            top_item = actor_breakdown[0]
            top_actor_kinopoisk_id = top_item.kinopoisk_id
            top_actor_name = top_item.label
            top_actor_count = top_item.count

        collection_deltas = await self._collection_deltas_in_window(
            user_id=user_id,
            window_start=month_start,
            window_end=month_end,
        )
        achievements_unlocked = await self._achievements_unlocked_in_window(
            user_id=user_id,
            window_start=month_start,
            window_end=month_end,
        )

        window_end_date = month_end.date()
        streak_map = await BatchUserRatingStreaksService.build(self._session).execute(
            [user_id],
            today_utc=window_end_date - dt.timedelta(days=1),
        )
        streak_current = streak_map[user_id].current if user_id in streak_map else 0
        streak_best_in_period = _max_consecutive_days_in_window(
            set(activity_by_day.keys()),
            window_start=month_start.date(),
            window_end_exclusive=window_end_date,
        )

        prev_year, prev_month = _previous_calendar_month(year, month)
        vs_previous_total_rated, vs_previous_average_rating = await self._vs_previous_month(
            user_id=user_id,
            total_rated=total_rated,
            average_rating=average_rating,
            prev_year=prev_year,
            prev_month=prev_month,
        )

        dominant_mood_after: str | None = None
        if mood_after_counter:
            dominant_mood_after = mood_after_counter.most_common(1)[0][0]
        dominant_company: str | None = None
        if company_counter:
            dominant_company = company_counter.most_common(1)[0][0]

        month_label = f'{_RU_MONTHS[month].capitalize()} {year}'

        collection_totals = await self._collection_film_totals_by_slug(
            [item.collection_slug for item in collection_deltas]
        )
        from services.personal_digest.build_personal_digest_fun_facts import (
            BuildPersonalDigestFunFactsService,
            build_digest_context_for_month,
        )

        fun_facts = BuildPersonalDigestFunFactsService.build().execute(
            build_digest_context_for_month(
                user_id=user_id,
                year=year,
                month=month,
                total_rated=total_rated,
                ratings=tuple(film.rating for film in films),
                genre_breakdown=genre_breakdown,
                decade_breakdown=decade_breakdown,
                marathons_unlocked=marathons_unlocked,
                collection_deltas=collection_deltas,
                new_countries_count=new_countries_count,
                streak_best_in_period=streak_best_in_period,
                collection_totals=collection_totals,
            )
        )

        return MonthlyRecap(
            user_id=user_id,
            year=year,
            month=month,
            month_label=month_label,
            total_rated=total_rated,
            average_rating=average_rating,
            top_films=top_films,
            new_stamps=new_stamps,
            marathons_unlocked=marathons_unlocked,
            peak_activity_date=peak_activity_date,
            peak_activity_count=peak_activity_count,
            genre_of_month=genre_of_month,
            genre_of_month_count=genre_of_month_count,
            top_director_name=top_director_name,
            top_director_count=top_director_count,
            top_director_kinopoisk_id=top_director_kinopoisk_id,
            top_country=top_country,
            top_country_count=top_country_count,
            new_countries_count=new_countries_count,
            genre_breakdown=genre_breakdown,
            decade_breakdown=decade_breakdown,
            director_breakdown=director_breakdown,
            franchise_breakdown=franchise_breakdown,
            top_actor_kinopoisk_id=top_actor_kinopoisk_id,
            top_actor_name=top_actor_name,
            top_actor_count=top_actor_count,
            actor_breakdown=actor_breakdown,
            collection_deltas=collection_deltas,
            achievements_unlocked=achievements_unlocked,
            streak_current=streak_current,
            streak_best_in_period=streak_best_in_period,
            vs_previous_total_rated=vs_previous_total_rated,
            vs_previous_average_rating=vs_previous_average_rating,
            dominant_mood_after=dominant_mood_after,
            dominant_company=dominant_company,
            fun_facts=fun_facts,
        )

    async def _collection_film_totals_by_slug(self, slugs: list[str]) -> dict[str, int]:
        if not slugs:
            return {}
        rows = (
            await self._session.execute(
                select(Collection.slug, func.count(CollectionFilm.id))
                .select_from(Collection)
                .join(CollectionFilm, CollectionFilm.collection_id == Collection.id)
                .where(Collection.slug.in_(slugs))
                .group_by(Collection.slug)
            )
        ).all()
        return {str(slug): int(count) for slug, count in rows}

    async def _count_new_countries_in_month(
        self,
        *,
        user_id: UUID,
        month_start: dt.datetime,
        month_countries: set[str],
    ) -> int:
        if not month_countries:
            return 0

        prior_rows = (
            await self._session.execute(
                select(Film.countries)
                .join(UserCard, UserCard.film_id == Film.id)
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    _completion_timestamp() < month_start,
                )
            )
        ).all()

        prior_countries: set[str] = set()
        for (countries,) in prior_rows:
            if not countries:
                continue
            for country in countries:
                if isinstance(country, str) and country.strip():
                    prior_countries.add(country.strip())

        return len(month_countries - prior_countries)

    async def find_latest_recap_month(self, user_id: UUID) -> tuple[int, int] | None:
        row = (
            await self._session.execute(
                select(
                    func.extract('year', _completion_timestamp()).label('y'),
                    func.extract('month', _completion_timestamp()).label('m'),
                )
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                )
                .group_by('y', 'm')
                .order_by(
                    func.extract('year', _completion_timestamp()).desc(),
                    func.extract('month', _completion_timestamp()).desc(),
                )
                .limit(1)
            )
        ).first()
        if row is None:
            return None
        return int(row.y), int(row.m)

    async def _stamps_unlocked_in_window(
        self,
        *,
        user_id: UUID,
        window_start: dt.datetime,
        window_end: dt.datetime,
    ) -> list[MonthlyRecapStampItem]:
        result = await ComputePassportStampsService.build(self._session).execute(user_id)
        items: list[MonthlyRecapStampItem] = []
        for stamp in result.stamps:
            if not stamp.unlocked or stamp.unlocked_at is None:
                continue
            unlocked_at = stamp.unlocked_at
            if unlocked_at.tzinfo is None:
                unlocked_at = unlocked_at.replace(tzinfo=dt.UTC)
            if window_start <= unlocked_at < window_end:
                items.append(
                    MonthlyRecapStampItem(
                        stamp_id=stamp.stamp_id,
                        title=stamp.title,
                        unlocked_at=unlocked_at,
                    )
                )
        items.sort(key=lambda item: item.unlocked_at)
        return items

    async def _marathons_unlocked_in_window(
        self,
        *,
        user_id: UUID,
        window_start: dt.datetime,
        window_end: dt.datetime,
    ) -> list[MonthlyRecapMarathonItem]:
        rows = (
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
                    UserAchievement.unlocked_at >= window_start,
                    UserAchievement.unlocked_at < window_end,
                )
                .order_by(UserAchievement.unlocked_at.asc())
            )
        ).all()
        items: list[MonthlyRecapMarathonItem] = []
        for slug, title, context, raw_unlocked_at in rows:
            unlocked_at = raw_unlocked_at
            if unlocked_at.tzinfo is None:
                unlocked_at = unlocked_at.replace(tzinfo=dt.UTC)
            label = str(title)
            if isinstance(context, dict):
                director = context.get('director_name')
                if director:
                    label = f'{title}: {director}'
            items.append(
                MonthlyRecapMarathonItem(
                    kind='marathon',
                    key=str(slug),
                    label=label,
                    unlocked_at=unlocked_at,
                )
            )
        items.sort(key=lambda item: item.unlocked_at)
        return items

    async def _actor_breakdown_in_window(
        self,
        *,
        user_id: UUID,
        window_start: dt.datetime,
        window_end: dt.datetime,
    ) -> list[MonthlyRecapActorItem]:
        rows = (
            await self._session.execute(
                select(
                    Person.kinopoisk_id,
                    Person.name,
                    func.count(UserCard.id),
                )
                .select_from(UserCard)
                .join(Film, Film.id == UserCard.film_id)
                .join(FilmActor, FilmActor.film_id == Film.id)
                .join(Person, Person.id == FilmActor.person_id)
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    _completion_timestamp() >= window_start,
                    _completion_timestamp() < window_end,
                )
                .group_by(Person.kinopoisk_id, Person.name)
                .order_by(desc(func.count(UserCard.id)), Person.name, Person.kinopoisk_id)
                .limit(5)
            )
        ).all()
        return [
            MonthlyRecapActorItem(
                kinopoisk_id=int(kinopoisk_id),
                label=str(name),
                count=int(count),
            )
            for kinopoisk_id, name, count in rows
        ]

    async def _collection_deltas_in_window(
        self,
        *,
        user_id: UUID,
        window_start: dt.datetime,
        window_end: dt.datetime,
    ) -> list[MonthlyRecapCollectionDeltaItem]:
        rows = (
            await self._session.execute(
                select(
                    Collection.slug,
                    Collection.title,
                    func.count(UserCard.id),
                )
                .select_from(UserCard)
                .join(Film, Film.id == UserCard.film_id)
                .join(CollectionFilm, CollectionFilm.film_id == Film.id)
                .join(Collection, Collection.id == CollectionFilm.collection_id)
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    _completion_timestamp() >= window_start,
                    _completion_timestamp() < window_end,
                )
                .group_by(Collection.id, Collection.slug, Collection.title)
                .order_by(desc(func.count(UserCard.id)), Collection.title, Collection.slug)
            )
        ).all()
        return [
            MonthlyRecapCollectionDeltaItem(
                collection_slug=str(slug),
                title=str(title),
                films_rated_in_period=int(count),
            )
            for slug, title, count in rows
        ]

    async def _achievements_unlocked_in_window(
        self,
        *,
        user_id: UUID,
        window_start: dt.datetime,
        window_end: dt.datetime,
    ) -> list[MonthlyRecapAchievementItem]:
        rows = (
            await self._session.execute(
                select(
                    Achievement.slug,
                    Achievement.title,
                    Achievement.rarity_percent,
                    UserAchievement.unlocked_at,
                )
                .select_from(UserAchievement)
                .join(Achievement, Achievement.id == UserAchievement.achievement_id)
                .where(
                    UserAchievement.user_id == user_id,
                    UserAchievement.unlocked_at >= window_start,
                    UserAchievement.unlocked_at < window_end,
                )
                .order_by(UserAchievement.unlocked_at.asc())
            )
        ).all()
        return [
            MonthlyRecapAchievementItem(
                slug=str(slug),
                title=str(title),
                rarity_percent=float(rarity_percent) if rarity_percent is not None else None,
            )
            for slug, title, rarity_percent, _unlocked_at in rows
        ]

    async def _vs_previous_month(
        self,
        *,
        user_id: UUID,
        total_rated: int,
        average_rating: float,
        prev_year: int,
        prev_month: int,
    ) -> tuple[int | None, float | None]:
        prev_start, prev_end = _month_bounds(prev_year, prev_month)
        prev_row = (
            await self._session.execute(
                select(
                    func.count(UserCard.id),
                    func.avg(UserCard.rating),
                ).where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    _completion_timestamp() >= prev_start,
                    _completion_timestamp() < prev_end,
                )
            )
        ).one()
        prev_total = int(prev_row[0] or 0)
        if prev_total == 0:
            return None, None
        prev_avg = round(float(prev_row[1] or 0.0), 1)
        return total_rated - prev_total, round(average_rating - prev_avg, 1)
