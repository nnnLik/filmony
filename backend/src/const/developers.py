"""Developer allowlist.

The allowlist is a code constant on purpose: it is never read from env, never
exposed to the frontend, and never logged in full. Adding or removing a
developer requires a code change and a deploy.
"""

from __future__ import annotations

import hmac

DEVELOPER_TELEGRAM_USER_IDS: frozenset[int] = frozenset({475835202})


def is_developer_telegram_id(telegram_user_id: int) -> bool:
    """Constant-time membership check for the developer allowlist."""
    candidate = str(telegram_user_id)
    return any(
        hmac.compare_digest(candidate, str(allowed)) for allowed in DEVELOPER_TELEGRAM_USER_IDS
    )
