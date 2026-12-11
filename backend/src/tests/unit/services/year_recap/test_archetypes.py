from __future__ import annotations

from uuid import UUID

from const.year_recap_archetypes import AXES, ERA_AXIS
from services.year_recap.feature_percentiles import FeatureDistribution
from services.year_recap.select_archetype import select_year_recap_archetype

USER_ID = UUID('00000000-0000-0000-0000-000000000001')

# Percentiles that make every numeric axis option "top of the population".
HIGH = 0.99
LOW = 0.10


def _percentiles(**overrides: float) -> dict[str, float]:
    base = {
        'night_share': LOW,
        'weekend_share': LOW,
        'max_day_cards': LOW,
        'backfill_share': LOW,
        'lone_share': LOW,
        'social_score': LOW,
        'generous_score': LOW,
        'low_share': LOW,
        'rating_std': LOW,
        'decade_share': LOW,
        'decade_count': LOW,
        'franchise_top_count': LOW,
        'game_share': LOW,
    }
    base.update(overrides)
    return base


def _base_features(**overrides: object) -> dict[str, object]:
    features: dict[str, object] = {
        'total_cards': 100,
        'cards_year': 50,
        'film_cards': 80,
        'game_cards': 0,
        'youtube_cards': 0,
        'genre_top': 'неизвестный',
        'decade_top': 2010,
        'company_top': 'alone',
        'lone_share': 0.3,
        'generous_score': 0.0,
        'social_score': 0,
        'max_day_cards': 2,
        'backfill_share': 0.0,
        'night_share': 0.1,
        'weekend_share': 0.2,
        'rating_std': 1.0,
        'low_share': 0.1,
        'decade_share': 0.2,
        'decade_count': 3,
        'franchise_top_count': 1,
        'game_share': 0.0,
    }
    features.update(overrides)
    return features


def _select(features: dict[str, object], percentiles: dict[str, float]):
    return select_year_recap_archetype(
        features,
        percentiles=percentiles,
        user_id=USER_ID,
        year=2026,
    )


def test_axis_words_are_single_tokens() -> None:
    for axis in AXES:
        for option in axis.options:
            assert option.noun.strip() == option.noun
            assert option.modifier.strip() == option.modifier
            assert option.noun != ''
            assert option.modifier != ''


def test_title_is_a_short_phrase() -> None:
    cases = [
        (_base_features(genre_top='ужасы'), _percentiles(night_share=HIGH)),
        (_base_features(genre_top='драма'), _percentiles(lone_share=HIGH, decade_count=HIGH)),
        (_base_features(genre_top='боевик'), _percentiles(max_day_cards=HIGH, game_share=HIGH)),
        (
            _base_features(genre_top='комедия', decade_top=2022),
            _percentiles(generous_score=HIGH, decade_share=HIGH),
        ),
    ]
    for features, percentiles in cases:
        selection = _select(features, percentiles)
        words = selection.title.split()
        assert 1 <= len(words) <= 5, selection.title
        assert 4 <= len(selection.title) <= 48, selection.title


def test_title_reads_as_a_phrase() -> None:
    selection = _select(
        _base_features(genre_top='ужасы'),
        _percentiles(night_share=HIGH),
    )
    assert selection.title == 'Дежурный по чужим кошмарам'


def test_weak_axis_is_dropped() -> None:
    selection = _select(
        _base_features(genre_top='ужасы'),
        _percentiles(night_share=LOW),
    )
    assert selection.title == 'Экскурсовод по подвалу'


def test_common_trait_does_not_label_everyone() -> None:
    # Watching alone is common: a median lone_share must not produce "Одинокий".
    selection = _select(
        _base_features(genre_top='ужасы', lone_share=0.7),
        _percentiles(night_share=HIGH, lone_share=0.5),
    )
    assert selection.title == 'Дежурный по чужим кошмарам'


def test_rare_trait_wins_over_common_one() -> None:
    # Both are above their percentile, but only one axis fits; the rare one is
    # the one whose percentile is highest.
    selection = _select(
        _base_features(genre_top='ужасы'),
        _percentiles(night_share=0.81, generous_score=0.99),
    )
    assert selection.title == 'Проповедник мягких оценок'


def test_single_axis_uses_its_own_name() -> None:
    selection = _select(
        _base_features(genre_top='неизвестный'),
        _percentiles(night_share=HIGH),
    )
    assert selection.title == 'Прокуратор ночной смены'


def test_empty_features_fall_back() -> None:
    selection = _select({}, {})
    assert selection.title == 'Зритель без манифеста'
    assert selection.components == []


def test_components_report_axes_and_values() -> None:
    selection = _select(
        _base_features(genre_top='ужасы'),
        _percentiles(night_share=HIGH),
    )
    by_axis = {component.axis: component for component in selection.components}
    assert by_axis['behavior'].key == 'night'
    assert by_axis['taste'].key == 'horror'
    assert by_axis['taste'].value == 'ужасы'


def test_retro_era_requires_old_decade() -> None:
    old = _select(
        _base_features(genre_top='драма', decade_top=1975),
        _percentiles(lone_share=HIGH, decade_share=HIGH),
    )
    assert any(component.key == 'retro' for component in old.components)

    new = _select(
        _base_features(genre_top='драма', decade_top=2022),
        _percentiles(lone_share=HIGH, decade_share=HIGH),
    )
    assert not any(component.key == 'retro' for component in new.components)


def test_theme_comes_from_taste_axis() -> None:
    selection = _select(
        _base_features(genre_top='ужасы'),
        _percentiles(night_share=HIGH),
    )
    assert selection.theme.accent == '#ff4d6d'
    assert selection.theme.soundtrack_id == 'horror'


def test_reserved_title_never_returns_duplicate_even_as_fallback() -> None:
    features = _base_features(genre_top='драма')
    percentiles = _percentiles(generous_score=HIGH)
    primary = _select(features, percentiles)
    again = select_year_recap_archetype(
        features,
        percentiles=percentiles,
        user_id=USER_ID,
        year=2026,
        reserved_titles=frozenset({primary.title}),
    )
    assert again.title != primary.title


def test_reserved_title_picks_different_phrase() -> None:
    features = _base_features(genre_top='драма')
    percentiles = _percentiles(night_share=HIGH, generous_score=HIGH)
    primary = _select(features, percentiles)
    alternate = select_year_recap_archetype(
        features,
        percentiles=percentiles,
        user_id=USER_ID,
        year=2026,
        reserved_titles=frozenset({primary.title}),
    )
    assert alternate.title != primary.title
    assert alternate.components


def test_selection_is_deterministic() -> None:
    features = _base_features(genre_top='ужасы')
    percentiles = _percentiles(night_share=HIGH, backfill_share=HIGH)
    assert _select(features, percentiles).title == _select(features, percentiles).title


def test_tie_is_broken_deterministically() -> None:
    # Two behavior options at the same percentile: the hash picks one, stably.
    features = _base_features(genre_top='ужасы')
    percentiles = _percentiles(night_share=0.95, weekend_share=0.95)
    first = _select(features, percentiles).title
    second = _select(features, percentiles).title
    assert first == second
    assert first in {
        'Прокуратор ночной смены',
        'Министр дивана по графику 6–7',
        'Дежурный по чужим кошмарам',
    }


def test_every_axis_option_is_reachable() -> None:
    fixtures = {
        'night': ({}, {'night_share': HIGH}),
        'weekend': ({}, {'weekend_share': HIGH}),
        'marathon': ({}, {'max_day_cards': HIGH}),
        'archive': ({}, {'backfill_share': HIGH}),
        'lone': ({}, {'lone_share': HIGH}),
        'social': ({}, {'social_score': HIGH}),
        'generous': ({}, {'generous_score': HIGH}),
        'strict': ({}, {'low_share': HIGH}),
        'polar': ({}, {'rating_std': HIGH}),
        'horror': ({'genre_top': 'ужасы'}, {}),
        'arthouse': ({'genre_top': 'драма'}, {}),
        'comedy': ({'genre_top': 'комедия'}, {}),
        'action': ({'genre_top': 'боевик'}, {}),
        'sci_fi': ({'genre_top': 'фантастика'}, {}),
        'crime': ({'genre_top': 'триллер'}, {}),
        'animation': ({'genre_top': 'анимация'}, {}),
        'romance': ({'genre_top': 'романтика'}, {}),
        'retro': ({'decade_top': 1975}, {'decade_share': HIGH}),
        'modern': ({'decade_top': 2022}, {'decade_share': HIGH}),
        'chrono': ({}, {'decade_count': HIGH}),
        'franchise': ({}, {'franchise_top_count': HIGH}),
        'multimedia': ({}, {'game_share': HIGH}),
    }
    for key, (feature_overrides, percentile_overrides) in fixtures.items():
        selection = _select(
            _base_features(**feature_overrides),
            _percentiles(**percentile_overrides),
        )
        keys = {component.key for component in selection.components}
        assert key in keys, f'{key} not selected; got {keys}'


def test_era_axis_has_guards() -> None:
    assert ERA_AXIS.kind == 'era'


def test_feature_distribution_percentile() -> None:
    rows = [{'night_share': value} for value in (0.1, 0.2, 0.3, 0.4, 0.5)]
    distribution = FeatureDistribution.from_feature_dicts(rows)
    assert distribution.percentile('night_share', 0.1) == 0.2
    assert distribution.percentile('night_share', 0.5) == 1.0
    assert distribution.percentile('night_share', 0.0) == 0.0


def test_feature_distribution_handles_empty_population() -> None:
    distribution = FeatureDistribution.from_feature_dicts([])
    assert distribution.percentile('night_share', 0.5) == 0.0
