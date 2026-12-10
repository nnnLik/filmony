from __future__ import annotations

import re
from dataclasses import dataclass
from typing import Literal


def country_slug(country: str) -> str:
    normalized = country.strip().lower()
    normalized = re.sub(r'[^a-z0-9]+', '_', normalized)
    return normalized.strip('_') or 'unknown'


PassportStampKind = Literal[
    'decade_first',
    'countries_total',
    'year_first_rated',
    'genres_total',
]


@dataclass(frozen=True, slots=True)
class PassportStampDefinition:
    stamp_id: str
    kind: PassportStampKind
    title: str
    description: str
    progress_target: int | None = None


PASSPORT_DECADES: tuple[int, ...] = tuple(range(1960, 2030, 10))
COUNTRIES_TOTAL_MILESTONES: tuple[int, ...] = (5, 10, 20)
GENRES_TOTAL_MILESTONES: tuple[int, ...] = (5, 10, 15)


def build_passport_stamp_catalog() -> tuple[PassportStampDefinition, ...]:
    stamps: list[PassportStampDefinition] = []
    for decade in PASSPORT_DECADES:
        stamps.append(
            PassportStampDefinition(
                stamp_id=f'decade_first_{decade}',
                kind='decade_first',
                title=f'Десятилетие {decade}-е',
                description=f'Первая оценка фильма {decade}-х годов',
            ),
        )
    for milestone in COUNTRIES_TOTAL_MILESTONES:
        stamps.append(
            PassportStampDefinition(
                stamp_id=f'countries_total_{milestone}',
                kind='countries_total',
                title=f'{milestone} стран',
                description=f'Оценил фильмы из {milestone} разных стран',
                progress_target=milestone,
            ),
        )
    for milestone in GENRES_TOTAL_MILESTONES:
        stamps.append(
            PassportStampDefinition(
                stamp_id=f'genres_total_{milestone}',
                kind='genres_total',
                title=f'{milestone} жанров',
                description=f'Оценил фильмы из {milestone} разных жанров',
                progress_target=milestone,
            ),
        )
    return tuple(stamps)


PASSPORT_STAMP_CATALOG: tuple[PassportStampDefinition, ...] = build_passport_stamp_catalog()

PASSPORT_STAMP_BY_ID: dict[str, PassportStampDefinition] = {
    stamp.stamp_id: stamp for stamp in PASSPORT_STAMP_CATALOG
}

MARATHON_UNLOCK_COUNT = 5
