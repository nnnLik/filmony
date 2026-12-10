"""Year recap archetype composition.

Instead of one label per achievement, an archetype is composed from up to three
axes:

- behavior — how the user watches (night, lone, marathon, ...)
- taste — what the user watches (horror, arthouse, comedy, ...)
- era — when and how widely (retro, chrono, multimedia, ...)

The title is built as ``[behavior] [taste] [era]`` and drops weak axes, so it is
always 2–3 words and describes the person rather than a single badge.

Each option carries a ``noun`` (a standalone name) and a ``modifier`` (a form
that reads naturally before a noun). The title uses modifiers so the phrase is
grammatical: «Ночной охотник за ужасами», «Строгий ценитель артхауса».

Thresholds are **percentiles**, not absolute values. A trait only counts when the
user is in the top slice of the population for it, so common habits like watching
alone do not label everyone the same way.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Literal

AxisKind = Literal['behavior', 'taste', 'era']


@dataclass(frozen=True, slots=True)
class AxisOption:
    """One candidate value on an axis with its scoring rule."""

    key: str
    # Standalone name, used when the option is the only axis.
    noun: str
    # Form that reads naturally before a noun, e.g. «Ночной», «за ужасами».
    modifier: str
    feature: str
    # Percentile cut-off: the user must be at or above this percentile.
    percentile: float
    accent: str
    accent_secondary: str
    texture: str
    icon: str
    soundtrack_id: str
    # For ``in`` matches the feature holds a label; otherwise a number.
    match: Literal['gte', 'in'] = 'gte'
    labels: frozenset[str] = frozenset()

    def score(self, features: dict[str, Any], percentiles: dict[str, float]) -> float:
        """Normalized strength in ``[0, 1]``; ``0`` means the axis does not apply.

        ``percentiles`` maps a feature name to the user's percentile rank (0..1)
        within the population. A label match (``in``) is binary.
        """
        actual = features.get(self.feature)
        if actual is None:
            return 0.0
        if self.match == 'in':
            return 1.0 if actual in self.labels else 0.0
        rank = percentiles.get(self.feature)
        if rank is None:
            return 0.0
        if rank < self.percentile:
            return 0.0
        span = 1.0 - self.percentile
        if span <= 0:
            return 1.0
        return min(1.0, (rank - self.percentile) / span)


@dataclass(frozen=True, slots=True)
class Axis:
    kind: AxisKind
    options: tuple[AxisOption, ...]
    # Minimum score for the axis to appear in the title.
    min_score: float = 0.35


BEHAVIOR_AXIS = Axis(
    kind='behavior',
    options=(
        AxisOption(
            key='night',
            noun='Ночной зритель',
            modifier='Ночной',
            feature='night_share',
            percentile=0.80,
            accent='#1e3a8a',
            accent_secondary='#a78bfa',
            texture='stars',
            icon='moon',
            soundtrack_id='horror',
        ),
        AxisOption(
            key='weekend',
            noun='Уикендный зритель',
            modifier='Уикендный',
            feature='weekend_share',
            percentile=0.80,
            accent='#5eead4',
            accent_secondary='#e8b86d',
            texture='dots',
            icon='calendar',
            soundtrack_id='comedy',
        ),
        AxisOption(
            key='marathon',
            noun='Марафонец',
            modifier='Марафонский',
            feature='max_day_cards',
            percentile=0.85,
            accent='#e8b86d',
            accent_secondary='#ff4d6d',
            texture='scanlines',
            icon='flame',
            soundtrack_id='action',
        ),
        AxisOption(
            key='archive',
            noun='Архивариус',
            modifier='Архивный',
            feature='backfill_share',
            percentile=0.80,
            accent='#d6b98c',
            accent_secondary='#a8895f',
            texture='paper',
            icon='archive',
            soundtrack_id='archive',
        ),
        AxisOption(
            key='lone',
            noun='Одиночка',
            modifier='Одинокий',
            feature='lone_share',
            percentile=0.90,
            accent='#1e3a8a',
            accent_secondary='#5eead4',
            texture='stars',
            icon='moon',
            soundtrack_id='drama',
        ),
        AxisOption(
            key='social',
            noun='Компанейский зритель',
            modifier='Компанейский',
            feature='social_score',
            percentile=0.80,
            accent='#e8b86d',
            accent_secondary='#5eead4',
            texture='dots',
            icon='users',
            soundtrack_id='social',
        ),
        AxisOption(
            key='generous',
            noun='Добрый критик',
            modifier='Добрый',
            feature='generous_score',
            percentile=0.80,
            accent='#5eead4',
            accent_secondary='#e8b86d',
            texture='soft_grain',
            icon='heart',
            soundtrack_id='comedy',
        ),
        AxisOption(
            key='strict',
            noun='Строгий критик',
            modifier='Строгий',
            feature='low_share',
            percentile=0.80,
            accent='#ff4d6d',
            accent_secondary='#1e3a8a',
            texture='scanlines',
            icon='gavel',
            soundtrack_id='drama',
        ),
        AxisOption(
            key='polar',
            noun='Полярный зритель',
            modifier='Полярный',
            feature='rating_std',
            percentile=0.80,
            accent='#ff4d6d',
            accent_secondary='#5eead4',
            texture='scanlines',
            icon='scale',
            soundtrack_id='drama',
        ),
    ),
)

TASTE_AXIS = Axis(
    kind='taste',
    options=(
        AxisOption(
            key='horror',
            noun='Охотник за ужасами',
            modifier='за ужасами',
            feature='genre_top',
            percentile=0.0,
            accent='#ff4d6d',
            accent_secondary='#5eead4',
            texture='scanlines',
            icon='knife',
            soundtrack_id='horror',
            match='in',
            labels=frozenset({'ужасы', 'horror'}),
        ),
        AxisOption(
            key='arthouse',
            noun='Ценитель артхауса',
            modifier='артхауса',
            feature='genre_top',
            percentile=0.0,
            accent='#a78bfa',
            accent_secondary='#5eead4',
            texture='grain',
            icon='wine',
            soundtrack_id='arthouse',
            match='in',
            labels=frozenset({'драма', 'документальный'}),
        ),
        AxisOption(
            key='comedy',
            noun='Любитель комедий',
            modifier='комедий',
            feature='genre_top',
            percentile=0.0,
            accent='#e8b86d',
            accent_secondary='#5eead4',
            texture='dots',
            icon='smile',
            soundtrack_id='comedy',
            match='in',
            labels=frozenset({'комедия'}),
        ),
        AxisOption(
            key='action',
            noun='Фанат экшена',
            modifier='экшена',
            feature='genre_top',
            percentile=0.0,
            accent='#ff8a3d',
            accent_secondary='#ff4d6d',
            texture='scanlines',
            icon='flame',
            soundtrack_id='action',
            match='in',
            labels=frozenset({'боевик', 'экшн', 'приключения'}),
        ),
        AxisOption(
            key='sci_fi',
            noun='Искатель фантастики',
            modifier='фантастики',
            feature='genre_top',
            percentile=0.0,
            accent='#5eead4',
            accent_secondary='#4f87ff',
            texture='stars',
            icon='planet',
            soundtrack_id='sci_fi',
            match='in',
            labels=frozenset({'фантастика', 'фэнтези'}),
        ),
        AxisOption(
            key='crime',
            noun='Любитель триллеров',
            modifier='триллеров',
            feature='genre_top',
            percentile=0.0,
            accent='#1e3a8a',
            accent_secondary='#ff4d6d',
            texture='scanlines',
            icon='magnifier',
            soundtrack_id='drama',
            match='in',
            labels=frozenset({'криминал', 'детектив', 'триллер'}),
        ),
        AxisOption(
            key='animation',
            noun='Друг анимации',
            modifier='анимации',
            feature='genre_top',
            percentile=0.0,
            accent='#ff8fb1',
            accent_secondary='#5eead4',
            texture='soft_grain',
            icon='star',
            soundtrack_id='comedy',
            match='in',
            labels=frozenset({'анимация', 'мультфильм'}),
        ),
        AxisOption(
            key='romance',
            noun='Романтик',
            modifier='романтики',
            feature='genre_top',
            percentile=0.0,
            accent='#ff8fb1',
            accent_secondary='#e8b86d',
            texture='soft_grain',
            icon='heart',
            soundtrack_id='romance',
            match='in',
            labels=frozenset({'романтика'}),
        ),
    ),
)

ERA_AXIS = Axis(
    kind='era',
    options=(
        AxisOption(
            key='retro',
            noun='Ретро-зритель',
            modifier='ретро',
            feature='decade_share',
            percentile=0.80,
            accent='#d6b98c',
            accent_secondary='#ff8fb1',
            texture='paper',
            icon='film',
            soundtrack_id='archive',
        ),
        AxisOption(
            key='modern',
            noun='Современный зритель',
            modifier='современный',
            feature='decade_share',
            percentile=0.80,
            accent='#5eead4',
            accent_secondary='#4f87ff',
            texture='pixel_grid',
            icon='sparkles',
            soundtrack_id='sci_fi',
        ),
        AxisOption(
            key='chrono',
            noun='Хронопутешественник',
            modifier='хроно',
            feature='decade_count',
            percentile=0.80,
            accent='#a78bfa',
            accent_secondary='#5eead4',
            texture='constellation',
            icon='hourglass',
            soundtrack_id='sci_fi',
        ),
        AxisOption(
            key='franchise',
            noun='Коллекционер франшиз',
            modifier='франшиз',
            feature='franchise_top_count',
            percentile=0.80,
            accent='#a78bfa',
            accent_secondary='#5eead4',
            texture='grain',
            icon='layers',
            soundtrack_id='sci_fi',
        ),
        AxisOption(
            key='multimedia',
            noun='Мультимедийный зритель',
            modifier='мультимедиа',
            feature='game_share',
            percentile=0.80,
            accent='#4f87ff',
            accent_secondary='#5eead4',
            texture='pixel_grid',
            icon='gamepad',
            soundtrack_id='action',
        ),
    ),
)

AXES: tuple[Axis, ...] = (BEHAVIOR_AXIS, TASTE_AXIS, ERA_AXIS)

# Era options only apply when the matching decade is dominant.
ERA_DECADE_GUARDS: dict[str, tuple[str, int]] = {
    'retro': ('decade_top', 1980),
    'modern': ('decade_top', 2020),
}

FALLBACK_TITLE = 'Всеядный зритель'
FALLBACK_THEME = {
    'accent': '#5eead4',
    'accent_secondary': '#e8b86d',
    'texture': 'dots',
    'icon': 'compass',
    'soundtrack_id': 'default',
}
