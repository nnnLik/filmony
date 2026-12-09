"""Computes percentile ranks for year recap features across the population."""

from __future__ import annotations

import bisect
from dataclasses import dataclass
from typing import Any

# Features that are ranked numerically. Label features (genre_top, decade_top,
# company_top) are not ranked.
RANKED_FEATURES: tuple[str, ...] = (
    'night_share',
    'weekend_share',
    'max_day_cards',
    'backfill_share',
    'lone_share',
    'social_score',
    'generous_score',
    'low_share',
    'rating_std',
    'decade_share',
    'decade_count',
    'franchise_top_count',
    'game_share',
)


@dataclass(frozen=True, slots=True)
class FeatureDistribution:
    """Sorted feature values used to rank a user against the population."""

    sorted_values: dict[str, list[float]]

    @classmethod
    def from_feature_dicts(cls, rows: list[dict[str, Any]]) -> FeatureDistribution:
        values: dict[str, list[float]] = {feature: [] for feature in RANKED_FEATURES}
        for row in rows:
            for feature in RANKED_FEATURES:
                value = row.get(feature)
                if value is None:
                    continue
                values[feature].append(float(value))
        for feature_values in values.values():
            feature_values.sort()
        return cls(sorted_values=values)

    def percentile(self, feature: str, value: float) -> float:
        """Share of the population at or below ``value`` (0..1)."""
        values = self.sorted_values.get(feature)
        if not values:
            return 0.0
        rank = bisect.bisect_right(values, value)
        return rank / len(values)

    def percentiles_for(self, features: dict[str, Any]) -> dict[str, float]:
        result: dict[str, float] = {}
        for feature in RANKED_FEATURES:
            value = features.get(feature)
            if value is None:
                continue
            result[feature] = self.percentile(feature, float(value))
        return result
