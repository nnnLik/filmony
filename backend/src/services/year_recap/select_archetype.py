"""Composes a year recap archetype from behavior, taste, and era axes."""

from __future__ import annotations

import hashlib
from dataclasses import dataclass, field
from typing import Any
from uuid import UUID

from const.year_recap_archetypes import (
    AXES,
    ERA_DECADE_GUARDS,
    FALLBACK_THEME,
    FALLBACK_TITLE,
    Axis,
    AxisOption,
)

BEHAVIOR_AXIS_KEY = 'behavior'
TASTE_AXIS_KEY = 'taste'
ERA_AXIS_KEY = 'era'

# Options whose scores are within this margin are treated as a tie and broken
# deterministically by a hash of the user and year.
TIE_MARGIN = 0.10


@dataclass(frozen=True, slots=True)
class ArchetypeComponent:
    axis: str
    key: str
    word: str
    score: float
    feature: str
    value: Any


@dataclass(frozen=True, slots=True)
class ArchetypeTheme:
    accent: str
    accent_secondary: str
    texture: str
    icon: str
    soundtrack_id: str


@dataclass(frozen=True, slots=True)
class ArchetypeSelection:
    title: str
    components: list[ArchetypeComponent] = field(default_factory=list)
    theme: ArchetypeTheme = field(
        default_factory=lambda: ArchetypeTheme(**FALLBACK_THEME),
    )


def _era_allowed(option: AxisOption, features: dict[str, Any]) -> bool:
    guard = ERA_DECADE_GUARDS.get(option.key)
    if guard is None:
        return True
    feature, bound = guard
    decade = features.get(feature)
    if decade is None:
        return False
    if option.key == 'retro':
        return int(decade) <= bound
    return int(decade) >= bound


def _tie_break(user_id: UUID, year: int, axis: str, key: str) -> str:
    raw = f'{user_id}:{year}:{axis}:{key}'.encode()
    return hashlib.sha256(raw).hexdigest()


def _pick(
    axis: Axis,
    features: dict[str, Any],
    percentiles: dict[str, float],
    *,
    user_id: UUID,
    year: int,
) -> ArchetypeComponent | None:
    scored: list[tuple[float, AxisOption]] = []
    for option in axis.options:
        if axis.kind == 'era' and not _era_allowed(option, features):
            continue
        score = option.score(features, percentiles)
        if score < axis.min_score:
            continue
        scored.append((score, option))

    if not scored:
        return None

    top_score = max(score for score, _ in scored)
    tied = [option for score, option in scored if top_score - score <= TIE_MARGIN]
    if len(tied) == 1:
        winner = tied[0]
    else:
        winner = max(
            tied,
            key=lambda option: _tie_break(user_id, year, axis.kind, option.key),
        )

    winner_score = next(score for score, option in scored if option is winner)
    return ArchetypeComponent(
        axis=axis.kind,
        key=winner.key,
        word=winner.word,
        score=round(winner_score, 4),
        feature=winner.feature,
        value=features.get(winner.feature),
    )


def _option(axis_key: str, option_key: str) -> AxisOption | None:
    for axis in AXES:
        if axis.kind != axis_key:
            continue
        for option in axis.options:
            if option.key == option_key:
                return option
    return None


def _theme_for(components: list[ArchetypeComponent]) -> ArchetypeTheme:
    by_axis = {component.axis: component for component in components}
    taste = by_axis.get(TASTE_AXIS_KEY)
    behavior = by_axis.get(BEHAVIOR_AXIS_KEY)
    era = by_axis.get(ERA_AXIS_KEY)

    if taste is not None:
        option = _option(TASTE_AXIS_KEY, taste.key)
        if option is not None:
            behavior_option = (
                _option(BEHAVIOR_AXIS_KEY, behavior.key) if behavior is not None else None
            )
            return ArchetypeTheme(
                accent=option.accent,
                accent_secondary=(
                    behavior_option.accent_secondary
                    if behavior_option is not None
                    else option.accent_secondary
                ),
                texture=option.texture,
                icon=option.icon,
                soundtrack_id=option.soundtrack_id,
            )
    for component, axis_key in ((behavior, BEHAVIOR_AXIS_KEY), (era, ERA_AXIS_KEY)):
        if component is None:
            continue
        option = _option(axis_key, component.key)
        if option is not None:
            return ArchetypeTheme(
                accent=option.accent,
                accent_secondary=option.accent_secondary,
                texture=option.texture,
                icon=option.icon,
                soundtrack_id=option.soundtrack_id,
            )
    return ArchetypeTheme(**FALLBACK_THEME)


def select_year_recap_archetype(
    features: dict[str, Any],
    *,
    percentiles: dict[str, float],
    user_id: UUID,
    year: int,
) -> ArchetypeSelection:
    """Picks the strongest option on each axis and composes the title.

    ``percentiles`` maps a feature name to the user's percentile rank (0..1) in
    the population, so thresholds describe rarity rather than raw values.

    Title order is ``[behavior] [taste] [era]``. Weak axes are dropped, so the
    result is 2–3 words.
    """
    components: list[ArchetypeComponent] = []
    for axis in AXES:
        component = _pick(
            axis,
            features,
            percentiles,
            user_id=user_id,
            year=year,
        )
        if component is not None:
            components.append(component)

    if not components:
        return ArchetypeSelection(
            title=FALLBACK_TITLE,
            components=[],
            theme=ArchetypeTheme(**FALLBACK_THEME),
        )

    ordered = {component.axis: component for component in components}
    words = [
        ordered[axis_key].word
        for axis_key in (BEHAVIOR_AXIS_KEY, TASTE_AXIS_KEY, ERA_AXIS_KEY)
        if axis_key in ordered
    ]

    if len(words) < 2:
        # A single axis is not a character; fall back to the neutral label.
        return ArchetypeSelection(
            title=FALLBACK_TITLE,
            components=components,
            theme=_theme_for(components),
        )

    return ArchetypeSelection(
        title=' '.join(words),
        components=components,
        theme=_theme_for(components),
    )
