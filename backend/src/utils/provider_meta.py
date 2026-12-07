"""Validation for client-supplied ``provider_meta`` blobs.

``provider_meta`` is stored as JSON and echoed back; without bounds it becomes a
cheap way to bloat the database and API responses. Keep it small, flat, and
string-valued.
"""

from __future__ import annotations

import orjson

PROVIDER_META_MAX_BYTES = 8 * 1024
_PROVIDER_META_MAX_KEYS = 32
_PROVIDER_META_MAX_DEPTH = 2


def _depth(value: object, level: int = 0) -> int:
    if isinstance(value, dict):
        if not value:
            return level
        return max(_depth(v, level + 1) for v in value.values())
    if isinstance(value, list):
        if not value:
            return level
        return max(_depth(v, level + 1) for v in value)
    return level


def validate_provider_meta(value: dict | None) -> dict | None:
    """Reject oversized, deeply nested, or non-string-keyed provider metadata."""
    if value is None:
        return None
    if not isinstance(value, dict):
        raise TypeError('provider_meta must be an object')
    if len(value) > _PROVIDER_META_MAX_KEYS:
        raise ValueError(f'provider_meta max {_PROVIDER_META_MAX_KEYS} keys')
    if _depth(value) > _PROVIDER_META_MAX_DEPTH:
        raise ValueError('provider_meta is nested too deeply')
    if len(orjson.dumps(value)) > PROVIDER_META_MAX_BYTES:
        raise ValueError(f'provider_meta max {PROVIDER_META_MAX_BYTES} bytes')
    return value
