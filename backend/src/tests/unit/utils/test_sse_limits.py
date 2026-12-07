from uuid import uuid4

import pytest

from utils.sse_limits import (
    MAX_SSE_PER_USER,
    SseLimitExceeded,
    reset_sse_limits_for_tests,
    sse_connection_slot,
)


@pytest.fixture(autouse=True)
def _reset() -> None:
    reset_sse_limits_for_tests()


@pytest.mark.asyncio
async def test_allows_up_to_limit() -> None:
    user_id = uuid4()
    slots = [sse_connection_slot(user_id) for _ in range(MAX_SSE_PER_USER)]
    for slot in slots:
        await slot.__aenter__()
    for slot in slots:
        await slot.__aexit__(None, None, None)


@pytest.mark.asyncio
async def test_rejects_over_limit() -> None:
    user_id = uuid4()
    slots = [sse_connection_slot(user_id) for _ in range(MAX_SSE_PER_USER)]
    for slot in slots:
        await slot.__aenter__()
    with pytest.raises(SseLimitExceeded):
        async with sse_connection_slot(user_id):
            pass
    for slot in slots:
        await slot.__aexit__(None, None, None)


@pytest.mark.asyncio
async def test_releases_slot_on_exit() -> None:
    user_id = uuid4()
    async with sse_connection_slot(user_id):
        pass
    # Slot released, so a fresh connection is allowed again.
    async with sse_connection_slot(user_id):
        pass
