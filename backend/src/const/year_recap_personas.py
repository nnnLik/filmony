"""Whole-title year recap personas (Spotify Wrapped style).

Titles are picked by scoring rules on recap features and population percentiles,
not by gluing axis modifiers. Axis components still feed badges and colors.
"""

from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass
from typing import Any

from const.year_recap_archetypes import FALLBACK_THEME, AxisOption


@dataclass(frozen=True, slots=True)
class PersonaTheme:
    accent: str
    accent_secondary: str
    texture: str
    icon: str
    soundtrack_id: str


def _theme(option: AxisOption) -> PersonaTheme:
    return PersonaTheme(
        accent=option.accent,
        accent_secondary=option.accent_secondary,
        texture=option.texture,
        icon=option.icon,
        soundtrack_id=option.soundtrack_id,
    )


def _pct(percentiles: dict[str, float], feature: str, minimum: float) -> float:
    rank = percentiles.get(feature)
    if rank is None or rank < minimum:
        return 0.0
    span = max(1e-6, 1.0 - minimum)
    return min(1.0, (rank - minimum) / span)


def _genre_is(features: dict[str, Any], labels: frozenset[str]) -> float:
    genre = features.get('genre_top')
    if genre is None:
        return 0.0
    return 1.0 if str(genre).casefold() in {label.casefold() for label in labels} else 0.0


@dataclass(frozen=True, slots=True)
class YearRecapPersona:
    key: str
    title: str
    theme: PersonaTheme
    min_score: float
    score: Callable[[dict[str, Any], dict[str, float]], float]


def _personas_from_axes() -> tuple[YearRecapPersona, ...]:
    from const.year_recap_archetypes import BEHAVIOR_AXIS, ERA_AXIS, TASTE_AXIS

    opts: dict[str, AxisOption] = {}
    for axis in (BEHAVIOR_AXIS, TASTE_AXIS, ERA_AXIS):
        for option in axis.options:
            opts[option.key] = option

    night = opts['night']
    weekend = opts['weekend']
    marathon = opts['marathon']
    archive = opts['archive']
    lone = opts['lone']
    generous = opts['generous']
    strict = opts['strict']
    polar = opts['polar']
    horror = opts['horror']
    arthouse = opts['arthouse']
    comedy = opts['comedy']
    action = opts['action']
    sci_fi = opts['sci_fi']
    retro = opts['retro']
    modern = opts['modern']
    chrono = opts['chrono']
    franchise = opts['franchise']
    multimedia = opts['multimedia']

    def blend(*parts: float) -> float:
        live = [part for part in parts if part > 0]
        if not live:
            return 0.0
        return sum(live) / len(live)

    def genre_fallback(
        labels: frozenset[str],
    ) -> Callable[[dict[str, Any], dict[str, float]], float]:
        def _score(f: dict[str, Any], _p: dict[str, float]) -> float:
            return _genre_is(f, labels) * 0.72

        return _score

    return (
        YearRecapPersona(
            key='night_curator',
            title='Прокуратор ночной смены',
            theme=_theme(night),
            min_score=0.55,
            score=lambda _f, p: (
                blend(
                    night,
                    max(_pct(p, 'low_share', 0.70), _pct(p, 'rating_std', 0.75)),
                )
                if (night := _pct(p, 'night_share', 0.75)) > 0
                and max(_pct(p, 'low_share', 0.70), _pct(p, 'rating_std', 0.75)) > 0
                else (night * 0.88 if (night := _pct(p, 'night_share', 0.75)) > 0 else 0.0)
            ),
        ),
        YearRecapPersona(
            key='night_horror',
            title='Дежурный по чужим кошмарам',
            theme=_theme(horror),
            min_score=0.55,
            score=lambda f, p: min(
                _pct(p, 'night_share', 0.70),
                _genre_is(f, horror.labels),
            ),
        ),
        YearRecapPersona(
            key='weekend_emperor',
            title='Министр дивана по графику 6–7',
            theme=_theme(weekend),
            min_score=0.55,
            score=lambda _f, p: _pct(p, 'weekend_share', 0.78),
        ),
        YearRecapPersona(
            key='marathon_runner',
            title='Куратор одного длинного сеанса',
            theme=_theme(marathon),
            min_score=0.55,
            score=lambda f, p: blend(
                _pct(p, 'max_day_cards', 0.82),
                min(1.0, float(f.get('burst_days') or 0) / 4.0),
            ),
        ),
        YearRecapPersona(
            key='archive_detective',
            title='Архивариус давно снятого',
            theme=_theme(archive),
            min_score=0.52,
            score=lambda f, p: blend(
                _pct(p, 'backfill_share', 0.75),
                min(1.0, float(f.get('burst_days') or 0) / 3.0),
            ),
        ),
        YearRecapPersona(
            key='treasure_hunter',
            title='Таможенник между десятилетиями',
            theme=_theme(chrono),
            min_score=0.52,
            score=lambda f, p: blend(
                _pct(p, 'decade_count', 0.78),
                min(1.0, float(f.get('country_count') or 0) / 12.0),
            ),
        ),
        YearRecapPersona(
            key='chrono_suitcase',
            title='Пограничник между эпохами',
            theme=_theme(chrono),
            min_score=0.55,
            score=lambda _f, p: _pct(p, 'decade_count', 0.85),
        ),
        YearRecapPersona(
            key='franchise_monk',
            title='Послушник одной франшизы',
            theme=_theme(franchise),
            min_score=0.55,
            score=lambda f, p: blend(
                _pct(p, 'franchise_top_count', 0.80),
                min(1.0, float(f.get('franchise_share') or 0) * 2.5),
            ),
        ),
        YearRecapPersona(
            key='director_devotee',
            title='Сектант с монтажной',
            theme=_theme(arthouse),
            min_score=0.50,
            score=lambda f, _p: min(
                1.0,
                float(f.get('director_top_count') or 0)
                / max(8.0, float(f.get('film_cards') or 1) * 0.22),
            ),
        ),
        YearRecapPersona(
            key='skeptic_in_comedy',
            title='Критик, которому не смешно',
            theme=_theme(comedy),
            min_score=0.52,
            score=lambda f, p: blend(_genre_is(f, comedy.labels), _pct(p, 'low_share', 0.72)),
        ),
        YearRecapPersona(
            key='gentle_critic',
            title='Проповедник мягких оценок',
            theme=_theme(generous),
            min_score=0.55,
            score=lambda _f, p: _pct(p, 'generous_score', 0.80),
        ),
        YearRecapPersona(
            key='strict_jury',
            title='Прокурор среднего балла',
            theme=_theme(strict),
            min_score=0.55,
            score=lambda _f, p: _pct(p, 'low_share', 0.78),
        ),
        YearRecapPersona(
            key='polar_judge',
            title='Метеоролог крайних оценок',
            theme=_theme(polar),
            min_score=0.55,
            score=lambda _f, p: _pct(p, 'rating_std', 0.80),
        ),
        YearRecapPersona(
            key='lone_shadow',
            title='Зритель без свидетелей',
            theme=_theme(lone),
            min_score=0.55,
            score=lambda _f, p: (
                blend(_pct(p, 'lone_share', 0.88), _pct(p, 'night_share', 0.65))
                if _pct(p, 'lone_share', 0.88) > 0
                else 0.0
            ),
        ),
        YearRecapPersona(
            key='retro_digger',
            title='Раскопщик плёночной эпохи',
            theme=_theme(retro),
            min_score=0.52,
            score=lambda f, p: (
                _pct(p, 'decade_share', 0.75)
                if f.get('decade_top') is not None and int(f['decade_top']) <= 1989
                else 0.0
            ),
        ),
        YearRecapPersona(
            key='neon_present',
            title='Житель неоновых титров',
            theme=_theme(modern),
            min_score=0.52,
            score=lambda f, p: (
                _pct(p, 'decade_share', 0.75)
                if f.get('decade_top') is not None and int(f['decade_top']) >= 2020
                else 0.0
            ),
        ),
        YearRecapPersona(
            key='multimedia_shaman',
            title='Жрец геймпада и ютуба',
            theme=_theme(multimedia),
            min_score=0.50,
            score=lambda f, p: blend(
                _pct(p, 'game_share', 0.70),
                min(1.0, float(f.get('youtube_cards') or 0) / 8.0),
            ),
        ),
        YearRecapPersona(
            key='horror_hunter',
            title='Экскурсовод по подвалу',
            theme=_theme(horror),
            min_score=0.45,
            score=genre_fallback(horror.labels),
        ),
        YearRecapPersona(
            key='arthouse_night',
            title='Ночной дозор артхауса',
            theme=_theme(arthouse),
            min_score=0.52,
            score=lambda f, p: min(
                _pct(p, 'night_share', 0.70),
                _genre_is(f, arthouse.labels),
            ),
        ),
        YearRecapPersona(
            key='action_volcano',
            title='Пиротехник боевика',
            theme=_theme(action),
            min_score=0.52,
            score=lambda f, p: min(
                _genre_is(f, action.labels),
                _pct(p, 'max_day_cards', 0.70),
            ),
        ),
        YearRecapPersona(
            key='sci_fi_seeker',
            title='Диспетчер чужих галактик',
            theme=_theme(sci_fi),
            min_score=0.45,
            score=genre_fallback(sci_fi.labels),
        ),
        YearRecapPersona(
            key='ten_zealot',
            title='Проповедник щедрых звёзд',
            theme=_theme(generous),
            min_score=0.50,
            score=lambda f, _p: min(1.0, float(f.get('high_share') or 0) * 1.8),
        ),
        YearRecapPersona(
            key='omnivore_wanderer',
            title='Дипломат всех жанров',
            theme=PersonaTheme(**FALLBACK_THEME),
            min_score=0.40,
            score=lambda f, _p: blend(
                min(1.0, float(f.get('decade_count') or 0) / 6.0),
                min(1.0, float(f.get('country_count') or 0) / 8.0),
            ),
        ),
    )


YEAR_RECAP_PERSONAS: tuple[YearRecapPersona, ...] = _personas_from_axes()

FALLBACK_PERSONA = YearRecapPersona(
    key='omnivore',
    title='Зритель без манифеста',
    theme=PersonaTheme(**FALLBACK_THEME),
    min_score=0.0,
    score=lambda _f, _p: 0.0,
)
