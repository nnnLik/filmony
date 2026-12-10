"""Per-user achievement metrics shared by unlock evaluation and progress display.

Both ``EvaluateAchievementsService`` (unlock) and ``ListUserAchievementsService`` (progress)
read from here so a user never sees progress that disagrees with the unlock rule.
"""

from __future__ import annotations

import datetime as dt
from dataclasses import dataclass, field
from typing import Self
from uuid import UUID

from sqlalchemy import func, select
from sqlalchemy.ext.asyncio import AsyncSession

from models.film import Film
from models.user_card import UserCard
from models.user_card import UserCard as _UserCard
from services.catalog.community_stats_dto import is_contrarian


def _meaningful_rated_card_criteria(*, user_id: UUID):
    """Local copy of the shared filter to avoid a circular import via ``services.collections``."""
    return (
        _UserCard.is_planned.is_(False),
        _UserCard.rating >= 1.0,
        _UserCard.film_id.is_not(None),
        _UserCard.user_id == user_id,
    )


HORROR_GENRE_MARKERS: tuple[str, ...] = ('ужасы', 'horror')
BINGE_DAY_MIN_RATINGS = 3
CONTRARIAN_MIN_COMMUNITY_RATINGS = 3
CONTRARIAN_MIN_DELTA = 4.0


@dataclass(frozen=True, slots=True)
class MarathonContext:
    """Best (largest) marathon group for a user, with the label used in notifications."""

    count: int
    label: str | None
    context: dict[str, object] | None


@dataclass(frozen=True, slots=True)
class AchievementMetrics:
    rated_count: int = 0
    countries_count: int = 0
    genres_count: int = 0
    decades_count: int = 0
    binge_days_count: int = 0
    horror_count: int = 0
    contrarian_count: int = 0
    director_marathon: MarathonContext = field(
        default_factory=lambda: MarathonContext(count=0, label=None, context=None)
    )
    franchise_marathon: MarathonContext = field(
        default_factory=lambda: MarathonContext(count=0, label=None, context=None)
    )

    def value_for(self, metric: str) -> int:
        if metric == 'director_marathon_count':
            return self.director_marathon.count
        if metric == 'franchise_marathon_count':
            return self.franchise_marathon.count
        return int(getattr(self, metric, 0))


def _decade(year: int | None) -> int | None:
    if year is None or year <= 0:
        return None
    return (year // 10) * 10


def _is_horror(genres: list[str]) -> bool:
    lowered = {str(genre).strip().lower() for genre in genres if str(genre).strip()}
    return any(marker in lowered for marker in HORROR_GENRE_MARKERS)


@dataclass
class ComputeAchievementMetricsService:
    """Aggregates every metric the achievement catalog needs for one user."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID) -> AchievementMetrics:
        rows = (
            await self._session.execute(
                select(
                    UserCard.id,
                    UserCard.rating,
                    UserCard.completed_at,
                    UserCard.created_at,
                    Film.year,
                    Film.genres,
                    Film.countries,
                    Film.primary_director_kinopoisk_id,
                    Film.primary_director_name,
                    Film.franchise_key,
                )
                .join(Film, Film.id == UserCard.film_id)
                .where(*_meaningful_rated_card_criteria(user_id=user_id))
            )
        ).all()

        rated_count = len(rows)
        countries: set[str] = set()
        genres: set[str] = set()
        decades: set[int] = set()
        horror_count = 0
        ratings_by_day: dict[dt.date, int] = {}
        director_groups: dict[int, list[tuple[dt.datetime, str | None]]] = {}
        franchise_groups: dict[str, list[tuple[dt.datetime, str | None]]] = {}

        for row in rows:
            for country in row.countries or []:
                normalized = str(country).strip().lower()
                if normalized:
                    countries.add(normalized)
            film_genres = [str(genre).strip() for genre in (row.genres or []) if str(genre).strip()]
            for genre in film_genres:
                genres.add(genre.lower())
            if _is_horror(film_genres):
                horror_count += 1

            decade = _decade(row.year)
            if decade is not None:
                decades.add(decade)

            completed_at = row.completed_at or row.created_at
            if completed_at is not None:
                if completed_at.tzinfo is None:
                    completed_at = completed_at.replace(tzinfo=dt.UTC)
                day = completed_at.date()
                ratings_by_day[day] = ratings_by_day.get(day, 0) + 1

                director_id = row.primary_director_kinopoisk_id
                if director_id is not None:
                    director_groups.setdefault(int(director_id), []).append(
                        (completed_at, row.primary_director_name)
                    )
                franchise_key = row.franchise_key
                if franchise_key:
                    franchise_groups.setdefault(str(franchise_key), []).append((completed_at, None))

        binge_days_count = sum(
            1 for count in ratings_by_day.values() if count >= BINGE_DAY_MIN_RATINGS
        )
        contrarian_count = await self._count_contrarian(user_id)

        return AchievementMetrics(
            rated_count=rated_count,
            countries_count=len(countries),
            genres_count=len(genres),
            decades_count=len(decades),
            binge_days_count=binge_days_count,
            horror_count=horror_count,
            contrarian_count=contrarian_count,
            director_marathon=self._best_director_marathon(director_groups),
            franchise_marathon=self._best_franchise_marathon(franchise_groups),
        )

    def _best_director_marathon(
        self,
        groups: dict[int, list[tuple[dt.datetime, str | None]]],
    ) -> MarathonContext:
        if not groups:
            return MarathonContext(count=0, label=None, context=None)
        director_id, entries = max(groups.items(), key=lambda item: len(item[1]))
        label = next((name for _, name in entries if name), None)
        return MarathonContext(
            count=len(entries),
            label=label,
            context={'director_kinopoisk_id': director_id, 'director_name': label},
        )

    def _best_franchise_marathon(
        self,
        groups: dict[str, list[tuple[dt.datetime, str | None]]],
    ) -> MarathonContext:
        if not groups:
            return MarathonContext(count=0, label=None, context=None)
        franchise_key, entries = max(groups.items(), key=lambda item: len(item[1]))
        return MarathonContext(
            count=len(entries),
            label=None,
            context={'franchise_key': franchise_key},
        )

    async def _count_contrarian(self, user_id: UUID) -> int:
        """Count rated cards whose rating diverges from the community average by 4+ points."""
        rows = (
            await self._session.execute(
                select(UserCard.film_id, UserCard.rating).where(
                    *_meaningful_rated_card_criteria(user_id=user_id)
                )
            )
        ).all()
        if not rows:
            return 0

        film_ids = [int(film_id) for film_id, _ in rows if film_id is not None]
        if not film_ids:
            return 0

        stats_rows = (
            await self._session.execute(
                select(
                    UserCard.film_id,
                    func.avg(UserCard.rating),
                    func.count(UserCard.id),
                )
                .where(
                    UserCard.film_id.in_(film_ids),
                    UserCard.is_planned.is_(False),
                    UserCard.rating >= 1,
                )
                .group_by(UserCard.film_id)
            )
        ).all()
        stats = {
            int(film_id): (float(avg) if avg is not None else None, int(count))
            for film_id, avg, count in stats_rows
        }

        contrarian = 0
        for film_id, rating in rows:
            if film_id is None:
                continue
            avg, count = stats.get(int(film_id), (None, 0))
            if count < CONTRARIAN_MIN_COMMUNITY_RATINGS:
                continue
            if is_contrarian(user_rating=float(rating), avg_rating=avg, ratings_count=count):
                contrarian += 1
        return contrarian
