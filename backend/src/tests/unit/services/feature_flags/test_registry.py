from __future__ import annotations

from const.feature_flags import DEVELOPER_BYPASS_FLAGS, FeatureFlag


def test_registry_contains_year_recap_flags() -> None:
    assert FeatureFlag.YEAR_RECAP_ENABLED in FeatureFlag
    assert FeatureFlag.YEAR_RECAP_PUBLIC_ENABLED in FeatureFlag
    assert FeatureFlag.YEAR_RECAP_MUSIC_ENABLED in FeatureFlag
    assert FeatureFlag.YEAR_RECAP_DETAILS_ENABLED in FeatureFlag
    assert FeatureFlag.YEAR_RECAP_SHARE_ENABLED in FeatureFlag
    assert FeatureFlag.YEAR_RECAP_TELEGRAM_ENABLED in FeatureFlag


def test_developer_bypass_covers_every_flag() -> None:
    assert frozenset(FeatureFlag) == DEVELOPER_BYPASS_FLAGS


def test_flag_values_are_stable_strings() -> None:
    assert FeatureFlag.YEAR_RECAP_ENABLED.value == 'year_recap_enabled'
    assert FeatureFlag.YEAR_RECAP_PUBLIC_ENABLED.value == 'year_recap_public_enabled'
