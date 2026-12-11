"""Composes a year recap archetype from behavior, taste, and era axes."""

from __future__ import annotations

import hashlib
from collections.abc import Iterable
from dataclasses import dataclass, field
from typing import Any
from uuid import UUID

from const.year_recap_archetypes import (
    AXES,
    ERA_DECADE_GUARDS,
    FALLBACK_THEME,
    Axis,
    AxisOption,
)
from const.year_recap_persona_overrides import custom_title, skipped_persona_keys
from const.year_recap_personas import FALLBACK_PERSONA, YEAR_RECAP_PERSONAS, PersonaTheme

BEHAVIOR_AXIS_KEY = 'behavior'
TASTE_AXIS_KEY = 'taste'
ERA_AXIS_KEY = 'era'

# Options whose scores are within this margin are treated as a tie and broken
# deterministically by a hash of the user and year.
TIE_MARGIN = 0.10
MAX_ALT_PER_AXIS = 6


@dataclass(frozen=True, slots=True)
class ArchetypeComponent:
    axis: str
    key: str
    noun: str
    modifier: str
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


def _component_from_option(
    axis: Axis,
    option: AxisOption,
    score: float,
    features: dict[str, Any],
) -> ArchetypeComponent:
    return ArchetypeComponent(
        axis=axis.kind,
        key=option.key,
        noun=option.noun,
        modifier=option.modifier,
        score=round(score, 4),
        feature=option.feature,
        value=features.get(option.feature),
    )


def _pick_ranked(
    axis: Axis,
    features: dict[str, Any],
    percentiles: dict[str, float],
    *,
    user_id: UUID,
    year: int,
) -> list[ArchetypeComponent]:
    scored: list[tuple[float, AxisOption]] = []
    for option in axis.options:
        if axis.kind == 'era' and not _era_allowed(option, features):
            continue
        score = option.score(features, percentiles)
        if score < axis.min_score:
            continue
        scored.append((score, option))

    if not scored:
        return []

    scored.sort(
        key=lambda item: (
            -item[0],
            _tie_break(user_id, year, axis.kind, item[1].key),
        ),
    )

    seen_keys: set[str] = set()
    ranked: list[ArchetypeComponent] = []
    for score, option in scored:
        if option.key in seen_keys:
            continue
        seen_keys.add(option.key)
        ranked.append(_component_from_option(axis, option, score, features))
        if len(ranked) >= MAX_ALT_PER_AXIS:
            break
    return ranked


def _pick(
    axis: Axis,
    features: dict[str, Any],
    percentiles: dict[str, float],
    *,
    user_id: UUID,
    year: int,
) -> ArchetypeComponent | None:
    ranked = _pick_ranked(axis, features, percentiles, user_id=user_id, year=year)
    return ranked[0] if ranked else None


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


def _persona_theme(theme: PersonaTheme) -> ArchetypeTheme:
    return ArchetypeTheme(
        accent=theme.accent,
        accent_secondary=theme.accent_secondary,
        texture=theme.texture,
        icon=theme.icon,
        soundtrack_id=theme.soundtrack_id,
    )


def rank_year_recap_personas(
    features: dict[str, Any],
    percentiles: dict[str, float],
    *,
    user_id: UUID,
    year: int,
) -> list[tuple[float, str]]:
    """Returns ``(score, title)`` sorted best-first, for previews and debugging."""
    ranked: list[tuple[float, str, str]] = []
    for persona in YEAR_RECAP_PERSONAS:
        score = persona.score(features, percentiles)
        if score < persona.min_score:
            continue
        tie = int(_tie_break(user_id, year, 'persona', persona.key)[:8], 16)
        ranked.append((score + tie * 1e-12, persona.title, persona.key))
    ranked.sort(key=lambda item: -item[0])
    return [(score, title) for score, title, _key in ranked]


def _compose_title(components: list[ArchetypeComponent]) -> str:
    """Builds a grammatical 2–3 word title.

    With a taste axis the phrase is ``[behavior] [taste-noun]``, e.g.
    «Ночной охотник за ужасами». Without taste it is
    ``[behavior] [era-noun]`` or ``[behavior] [era-modifier]``.
    """
    by_axis = {component.axis: component for component in components}
    behavior = by_axis.get(BEHAVIOR_AXIS_KEY)
    taste = by_axis.get(TASTE_AXIS_KEY)
    era = by_axis.get(ERA_AXIS_KEY)

    if behavior is not None and taste is not None:
        return f'{behavior.modifier} {taste.noun.lower()}'
    if behavior is not None and era is not None:
        return f'{behavior.modifier} {era.noun}'
    if taste is not None and era is not None:
        return f'{era.modifier} {taste.noun}'

    single = behavior or taste or era
    return single.noun if single is not None else FALLBACK_PERSONA.title


def _normalize_title(title: str) -> str:
    return title.casefold().strip()


def _selection_from_components(components: list[ArchetypeComponent]) -> ArchetypeSelection:
    return ArchetypeSelection(
        title=_compose_title(components),
        components=components,
        theme=_theme_for(components),
    )


def _selection_rank(selection: ArchetypeSelection) -> float:
    return sum(component.score for component in selection.components) + 0.05 * len(
        selection.components,
    )


def _component_key(components: list[ArchetypeComponent]) -> tuple[tuple[str, str], ...]:
    return tuple((component.axis, component.key) for component in components)


def _primary_components(
    ranked_by_axis: dict[str, list[ArchetypeComponent]],
) -> list[ArchetypeComponent]:
    components: list[ArchetypeComponent] = []
    for axis in AXES:
        options = ranked_by_axis.get(axis.kind, [])
        if options:
            components.append(options[0])
    return components


def _iter_candidate_component_sets(
    ranked_by_axis: dict[str, list[ArchetypeComponent]],
) -> list[list[ArchetypeComponent]]:
    base = _primary_components(ranked_by_axis)
    seen: set[tuple[tuple[str, str], ...]] = set()
    sets: list[list[ArchetypeComponent]] = []

    def add(components: list[ArchetypeComponent]) -> None:
        if not components:
            return
        key = _component_key(components)
        if key in seen:
            return
        seen.add(key)
        sets.append(components)

    add(base)

    for drop_axis in (BEHAVIOR_AXIS_KEY, TASTE_AXIS_KEY, ERA_AXIS_KEY):
        add([component for component in base if component.axis != drop_axis])

    for axis in AXES:
        alts = ranked_by_axis.get(axis.kind, [])[1:MAX_ALT_PER_AXIS]
        for alt in alts:
            add([component for component in base if component.axis != axis.kind] + [alt])
            for drop_axis in (BEHAVIOR_AXIS_KEY, TASTE_AXIS_KEY, ERA_AXIS_KEY):
                if drop_axis == axis.kind:
                    continue
                subset = [component for component in base if component.axis != drop_axis]
                subset = [component for component in subset if component.axis != axis.kind]
                add([*subset, alt])

    for axis in AXES:
        for opt in ranked_by_axis.get(axis.kind, [])[:MAX_ALT_PER_AXIS]:
            add([opt])

    return sets


def _candidate_selections(
    features: dict[str, Any],
    percentiles: dict[str, float],
    *,
    user_id: UUID,
    year: int,
) -> list[ArchetypeSelection]:
    ranked_by_axis = {
        axis.kind: _pick_ranked(axis, features, percentiles, user_id=user_id, year=year)
        for axis in AXES
    }
    if not any(ranked_by_axis.values()):
        return [
            ArchetypeSelection(
                title=FALLBACK_PERSONA.title,
                components=[],
                theme=ArchetypeTheme(**FALLBACK_THEME),
            ),
        ]

    by_title: dict[str, ArchetypeSelection] = {}
    for component_set in _iter_candidate_component_sets(ranked_by_axis):
        selection = _selection_from_components(component_set)
        key = _normalize_title(selection.title)
        current = by_title.get(key)
        if current is None or _selection_rank(selection) > _selection_rank(current):
            by_title[key] = selection

    return sorted(by_title.values(), key=_selection_rank, reverse=True)


def select_year_recap_archetype(
    features: dict[str, Any],
    *,
    percentiles: dict[str, float],
    user_id: UUID,
    year: int,
    reserved_titles: Iterable[str] | None = None,
) -> ArchetypeSelection:
    """Picks a whole-title persona; axis components still power badges and theme fallbacks.

    When ``reserved_titles`` is set (other users' recap titles for the same year),
    the next-best persona is chosen so titles do not collide in a small cohort.
    """
    reserved = {_normalize_title(title) for title in (reserved_titles or ()) if title.strip()}
    ranked_by_axis = {
        axis.kind: _pick_ranked(axis, features, percentiles, user_id=user_id, year=year)
        for axis in AXES
    }
    components = _primary_components(ranked_by_axis)
    if not any(ranked_by_axis.values()):
        return ArchetypeSelection(
            title=FALLBACK_PERSONA.title,
            components=[],
            theme=_persona_theme(FALLBACK_PERSONA.theme),
        )

    disallowed = skipped_persona_keys(user_id)
    persona_ranked: list[tuple[float, Any]] = []
    for persona in YEAR_RECAP_PERSONAS:
        if persona.key in disallowed:
            continue
        score = persona.score(features, percentiles)
        if score < persona.min_score:
            continue
        tie = int(_tie_break(user_id, year, 'persona', persona.key)[:8], 16)
        persona_ranked.append((score + tie * 1e-12, persona))
    persona_ranked.sort(key=lambda item: -item[0])

    title_override = custom_title(user_id, year)

    def _selection_for(persona: Any, title: str) -> ArchetypeSelection:
        return ArchetypeSelection(
            title=title,
            components=components,
            theme=_persona_theme(persona.theme),
        )

    for _score, persona in persona_ranked:
        candidates = [persona.title]
        if title_override is not None:
            candidates = [title_override, persona.title]
        for title in candidates:
            if _normalize_title(title) not in reserved:
                return _selection_for(persona, title)

    fallback_title = FALLBACK_PERSONA.title
    if _normalize_title(fallback_title) not in reserved:
        return ArchetypeSelection(
            title=fallback_title,
            components=components,
            theme=_persona_theme(FALLBACK_PERSONA.theme),
        )

    for _score, persona in persona_ranked:
        candidate = f'{persona.title} · {year}'
        if _normalize_title(candidate) not in reserved:
            return _selection_for(persona, candidate)

    disambiguated = f'{fallback_title} · {year}'
    return ArchetypeSelection(
        title=disambiguated,
        components=components,
        theme=_persona_theme(FALLBACK_PERSONA.theme),
    )
