"""Per-user cap on concurrent Server-Sent-Events connections.

Each open SSE stream holds an ``asyncio.Queue``, a socket, and (for watch parties)
a Redis pub/sub subscription. Without a cap one authenticated user can open
thousands of streams and exhaust a worker. This in-process limiter bounds the
number of concurrent streams per user; it is released in ``finally``.
"""

from __future__ import annotations

import asyncio
from collections import defaultdict
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from uuid import UUID

from conf import settings

MAX_SSE_PER_USER = 2

_counts: dict[UUID, int] = defaultdict(int)
_lock = asyncio.Lock()


class SseLimitExceeded(Exception):
    pass


def reset_sse_limits_for_tests() -> None:
    _counts.clear()


@asynccontextmanager
async def sse_connection_slot(user_id: UUID) -> AsyncIterator[None]:
    """Reserve one SSE slot for ``user_id``; raise ``SseLimitExceeded`` when over the cap."""
    limit = MAX_SSE_PER_USER
    async with _lock:
        if _counts[user_id] >= limit:
            raise SseLimitExceeded
        _counts[user_id] += 1
    try:
        yield
    finally:
        async with _lock:
            _counts[user_id] -= 1
            if _counts[user_id] <= 0:
                _counts.pop(user_id, None)


def sse_idle_timeout_seconds() -> float:
    return 2.0 if settings.app.is_test else 600.0
