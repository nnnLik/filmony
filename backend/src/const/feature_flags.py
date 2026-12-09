"""Feature flag registry.

Flags are resolved on the server. A developer with developer mode enabled gets
every flag in ``DEVELOPER_BYPASS_FLAGS`` forced to ``True`` so new features can
be exercised on prod before a public rollout.
"""

from __future__ import annotations

from enum import StrEnum


class FeatureFlag(StrEnum):
    YEAR_RECAP_ENABLED = 'year_recap_enabled'
    YEAR_RECAP_PUBLIC_ENABLED = 'year_recap_public_enabled'
    YEAR_RECAP_MUSIC_ENABLED = 'year_recap_music_enabled'
    YEAR_RECAP_DETAILS_ENABLED = 'year_recap_details_enabled'
    YEAR_RECAP_SHARE_ENABLED = 'year_recap_share_enabled'
    YEAR_RECAP_TELEGRAM_ENABLED = 'year_recap_telegram_enabled'


DEVELOPER_BYPASS_FLAGS: frozenset[FeatureFlag] = frozenset(FeatureFlag)
