"""Achievement catalog v2: tiered milestone and marathon families plus collection achievements.

Every tier is a separate catalog row with its own rarity. Tiers are cumulative: unlocking a
higher tier never revokes a lower one. Collection achievements are seeded from ``Collection``
rows by ``manage_seed_achievements.py`` and are not listed here.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Literal

from models.achievement import AchievementKind

ProgressMetric = Literal[
    'rated_count',
    'countries_count',
    'genres_count',
    'decades_count',
    'binge_days_count',
    'horror_count',
    'contrarian_count',
    'director_marathon_count',
    'franchise_marathon_count',
]


@dataclass(frozen=True, slots=True)
class AchievementTierDefinition:
    slug: str
    kind: AchievementKind
    family_slug: str
    tier: int
    target_value: int
    progress_metric: ProgressMetric
    title: str
    description: str
    icon_key: str
    sort_order: int


def _family(
    *,
    family_slug: str,
    kind: AchievementKind,
    metric: ProgressMetric,
    icon_key: str,
    sort_order: int,
    title_template: str,
    description_template: str,
    tiers: tuple[int, ...],
) -> tuple[AchievementTierDefinition, ...]:
    return tuple(
        AchievementTierDefinition(
            slug=f'{family_slug}-{target}',
            kind=kind,
            family_slug=family_slug,
            tier=index + 1,
            target_value=target,
            progress_metric=metric,
            title=title_template.format(target=target),
            description=description_template.format(target=target),
            icon_key=icon_key,
            sort_order=sort_order,
        )
        for index, target in enumerate(tiers)
    )


ACHIEVEMENT_TIER_CATALOG: tuple[AchievementTierDefinition, ...] = (
    *_family(
        family_slug='rated-count',
        kind=AchievementKind.milestone,
        metric='rated_count',
        icon_key='film',
        sort_order=10,
        title_template='Киноман {target}',
        description_template='Оценить {target} фильмов',
        tiers=(10, 50, 100, 500),
    ),
    *_family(
        family_slug='countries',
        kind=AchievementKind.milestone,
        metric='countries_count',
        icon_key='globe',
        sort_order=20,
        title_template='Путешественник {target}',
        description_template='Оценить фильмы из {target} разных стран',
        tiers=(5, 10, 20),
    ),
    *_family(
        family_slug='genres',
        kind=AchievementKind.milestone,
        metric='genres_count',
        icon_key='masks',
        sort_order=30,
        title_template='Жанровед {target}',
        description_template='Оценить фильмы из {target} разных жанров',
        tiers=(5, 10, 15),
    ),
    *_family(
        family_slug='decades',
        kind=AchievementKind.milestone,
        metric='decades_count',
        icon_key='clock',
        sort_order=40,
        title_template='Хроно-путешественник {target}',
        description_template='Оценить фильмы из {target} разных десятилетий',
        tiers=(3, 5, 7),
    ),
    *_family(
        family_slug='binge-days',
        kind=AchievementKind.milestone,
        metric='binge_days_count',
        icon_key='flame',
        sort_order=50,
        title_template='Кино-марафонец {target}',
        description_template='{target} дней с тремя и более оценками',
        tiers=(1, 10, 50),
    ),
    *_family(
        family_slug='horror',
        kind=AchievementKind.milestone,
        metric='horror_count',
        icon_key='ghost',
        sort_order=60,
        title_template='Хоррор-выживший {target}',
        description_template='Оценить {target} фильмов ужасов',
        tiers=(5, 25, 100),
    ),
    *_family(
        family_slug='contrarian',
        kind=AchievementKind.milestone,
        metric='contrarian_count',
        icon_key='scale',
        sort_order=70,
        title_template='Против течения {target}',
        description_template='{target} оценок, расходящихся с сообществом на 4+ балла',
        tiers=(1, 10, 50),
    ),
    *_family(
        family_slug='director-marathon',
        kind=AchievementKind.marathon,
        metric='director_marathon_count',
        icon_key='clapperboard',
        sort_order=80,
        title_template='Режиссёрский марафон {target}',
        description_template='Оценить {target} фильмов одного режиссёра',
        tiers=(5, 10, 25),
    ),
    *_family(
        family_slug='franchise-marathon',
        kind=AchievementKind.marathon,
        metric='franchise_marathon_count',
        icon_key='layers',
        sort_order=90,
        title_template='Франшиза {target}',
        description_template='Оценить {target} фильмов одной франшизы',
        tiers=(5, 10),
    ),
)

ACHIEVEMENT_TIER_BY_SLUG: dict[str, AchievementTierDefinition] = {
    definition.slug: definition for definition in ACHIEVEMENT_TIER_CATALOG
}

# Slugs produced by the retired passport stamp system. They are never seeded as achievements,
# but the cleanup step guards against leftovers from manual inserts.
RETIRED_STAMP_PREFIXES: tuple[str, ...] = (
    'director_first_',
    'country_first_',
    'first_rating_',
    'director_fan_',
    'countries_total_',
    'countries_5_in_',
    'genres_total_',
    'decade_first_',
    'chrono_year_',
    'year_first_rated',
    'binge_day',
    'horror_survivor',
    'high_streak_',
    'mood_swings',
)

RARITY_TIER_COMMON = 'common'
RARITY_TIER_UNCOMMON = 'uncommon'
RARITY_TIER_RARE = 'rare'
RARITY_TIER_EPIC = 'epic'
RARITY_TIER_LEGENDARY = 'legendary'

RarityTier = Literal['common', 'uncommon', 'rare', 'epic', 'legendary']


def rarity_tier_for_percent(rarity_percent: float | None) -> RarityTier | None:
    """Bucket a holder share into a display rarity tier."""
    if rarity_percent is None:
        return None
    if rarity_percent >= 20.0:
        return RARITY_TIER_COMMON
    if rarity_percent >= 5.0:
        return RARITY_TIER_UNCOMMON
    if rarity_percent >= 1.0:
        return RARITY_TIER_RARE
    if rarity_percent >= 0.1:
        return RARITY_TIER_EPIC
    return RARITY_TIER_LEGENDARY
