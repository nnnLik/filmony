from __future__ import annotations

import datetime as dt
from dataclasses import dataclass, field
from typing import Any
from uuid import UUID


def year_bounds(year: int) -> tuple[dt.datetime, dt.datetime]:
    start = dt.datetime(year, 1, 1, tzinfo=dt.UTC)
    end = dt.datetime(year + 1, 1, 1, tzinfo=dt.UTC)
    return start, end


@dataclass(frozen=True, slots=True)
class YearRecapFilmItem:
    card_id: int
    film_id: int | None
    catalog_item_id: int | None
    title: str
    poster_url: str | None
    rating: float
    year: int | None = None
    kinopoisk_id: int | None = None


@dataclass(frozen=True, slots=True)
class YearRecapDistributionItem:
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class YearRecapDecadeItem:
    decade_start: int
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class YearRecapPersonItem:
    kinopoisk_id: int
    label: str
    count: int
    poster_url: str | None = None


@dataclass(frozen=True, slots=True)
class YearRecapFranchiseItem:
    franchise_key: str
    label: str
    count: int


@dataclass(frozen=True, slots=True)
class YearRecapMonthBar:
    month: int
    count: int


@dataclass(frozen=True, slots=True)
class YearRecapActivity:
    cards_year: int
    ratings_year: int
    comments_year: int
    reactions_year: int
    posts_year: int
    coview_year: int
    quiz_sessions_year: int
    active_months: int
    monthly_bars: list[YearRecapMonthBar]
    peak_month: int | None
    max_day_cards: int
    burst_days: int
    backfill_share: float
    night_share: float
    weekend_share: float
    longest_streak: int


@dataclass(frozen=True, slots=True)
class YearRecapArchive:
    total_cards: int
    film_cards: int
    game_cards: int
    youtube_cards: int
    manual_cards: int
    archive_min_year: int | None
    archive_max_year: int | None
    decade_count: int
    country_count: int
    oldest_film: YearRecapFilmItem | None
    newest_film: YearRecapFilmItem | None


@dataclass(frozen=True, slots=True)
class YearRecapTaste:
    genre_breakdown: list[YearRecapDistributionItem]
    decade_breakdown: list[YearRecapDecadeItem]
    country_breakdown: list[YearRecapDistributionItem]
    tag_breakdown: list[YearRecapDistributionItem]
    mood_breakdown: list[YearRecapDistributionItem]
    company_breakdown: list[YearRecapDistributionItem]


@dataclass(frozen=True, slots=True)
class YearRecapPeople:
    director_breakdown: list[YearRecapPersonItem]
    actor_breakdown: list[YearRecapPersonItem]
    franchise_breakdown: list[YearRecapFranchiseItem]


@dataclass(frozen=True, slots=True)
class YearRecapContrast:
    avg_user_rating: float
    avg_kinopoisk: float | None
    avg_imdb: float | None
    delta_kinopoisk: float | None
    delta_imdb: float | None
    most_underrated: YearRecapFilmItem | None
    most_overrated: YearRecapFilmItem | None


@dataclass(frozen=True, slots=True)
class YearRecapTop:
    top_films_year: list[YearRecapFilmItem]
    top_films_all_time: list[YearRecapFilmItem]
    top_games: list[YearRecapFilmItem]
    top_youtube: list[YearRecapFilmItem]


@dataclass(frozen=True, slots=True)
class YearRecapFirsts:
    first_card_ever: YearRecapFilmItem | None
    first_card_year: YearRecapFilmItem | None
    first_rating_10: YearRecapFilmItem | None
    first_rating_1: YearRecapFilmItem | None
    first_country: str | None
    first_director: str | None
    first_game: YearRecapFilmItem | None
    first_youtube: YearRecapFilmItem | None


@dataclass(frozen=True, slots=True)
class YearRecapAchievements:
    marathons: list[dict[str, Any]]
    collections: list[dict[str, Any]]
    achievements: list[dict[str, Any]]
    stamps: list[dict[str, Any]]
    rarest_achievement: dict[str, Any] | None


@dataclass(frozen=True, slots=True)
class YearRecapSocial:
    taste_match_top: list[dict[str, Any]]
    quiz_knowledge: float | None
    controversy: dict[str, Any] | None
    top_companion: str | None


@dataclass(frozen=True, slots=True)
class YearRecapCommunity:
    most_added_film_year: dict[str, Any] | None
    highest_rated_film_year: dict[str, Any] | None
    community_avg_rating: float | None
    percentiles: dict[str, float]


@dataclass(frozen=True, slots=True)
class YearRecapArchetypePayload:
    id: str
    title: str
    description: str
    matched_features: dict[str, Any]


@dataclass(frozen=True, slots=True)
class YearRecapThemePayload:
    accent: str
    accent_secondary: str
    texture: str
    icon: str


@dataclass(frozen=True, slots=True)
class YearRecapSoundtrackPayload:
    id: str
    url: str
    title: str
    mood: str


@dataclass(frozen=True, slots=True)
class YearRecapSlide:
    kind: str
    eyebrow: str
    big_value: str
    headline: str
    twist: str
    data: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True, slots=True)
class YearRecapPayload:
    user_id: UUID
    year: int
    is_final: bool
    generated_at: dt.datetime
    payload_version: int
    features: dict[str, Any]
    activity: YearRecapActivity
    archive: YearRecapArchive
    taste: YearRecapTaste
    people: YearRecapPeople
    contrast: YearRecapContrast
    top: YearRecapTop
    firsts: YearRecapFirsts
    achievements: YearRecapAchievements
    social: YearRecapSocial
    community: YearRecapCommunity
    archetype: YearRecapArchetypePayload
    theme: YearRecapThemePayload
    soundtrack: YearRecapSoundtrackPayload
    slides: list[YearRecapSlide]
