from __future__ import annotations

from unittest.mock import AsyncMock, MagicMock
from uuid import uuid4

import pytest

from services.feed_posts.validate_feed_post_body import (
    FEED_POST_BODY_MAX_LEN,
    FeedPostBodyValidationError,
    validate_feed_post_body,
)


def _catalog_session(rows: list[tuple[int, str]]) -> AsyncMock:
    result = MagicMock()
    result.all.return_value = rows
    session = AsyncMock()
    session.execute = AsyncMock(return_value=result)
    return session


@pytest.mark.asyncio
async def test_validate_feed_post_rejects_legacy_unicode_token() -> None:
    session = _catalog_session([(12, 'gasp')])
    with pytest.raises(FeedPostBodyValidationError, match='legacy reaction'):
        await validate_feed_post_body(
            'вау ⟦r12⟧ класс',
            session,
            author_user_id=uuid4(),
        )


@pytest.mark.asyncio
async def test_validate_feed_post_accepts_known_shortcode() -> None:
    session = _catalog_session([(12, 'gasp')])
    body, _mentions = await validate_feed_post_body(
        'вау :gasp: класс',
        session,
        author_user_id=uuid4(),
    )
    assert body == 'вау :gasp: класс'


@pytest.mark.asyncio
async def test_validate_feed_post_keeps_unknown_colon_shortcode() -> None:
    session = _catalog_session([(12, 'gasp')])
    body, _mentions = await validate_feed_post_body(
        'hello :foo: there',
        session,
        author_user_id=uuid4(),
    )
    assert body == 'hello :foo: there'


@pytest.mark.asyncio
async def test_validate_feed_post_rejects_legacy_spoiler() -> None:
    session = _catalog_session([])
    with pytest.raises(FeedPostBodyValidationError, match='legacy spoiler'):
        await validate_feed_post_body(
            '⟦S⟧секрет⟦/S⟧',
            session,
            author_user_id=uuid4(),
        )


@pytest.mark.asyncio
async def test_validate_feed_post_skips_catalog_load_without_colon() -> None:
    session = AsyncMock()
    session.execute = AsyncMock()
    body, _mentions = await validate_feed_post_body(
        'plain post',
        session,
        author_user_id=uuid4(),
    )
    assert body == 'plain post'
    session.execute.assert_not_called()


@pytest.mark.asyncio
async def test_validate_feed_post_rejects_oversize() -> None:
    session = AsyncMock()
    session.execute = AsyncMock()
    with pytest.raises(
        FeedPostBodyValidationError,
        match=f'body max length is {FEED_POST_BODY_MAX_LEN}',
    ):
        await validate_feed_post_body(
            'x' * (FEED_POST_BODY_MAX_LEN + 1),
            session,
            author_user_id=uuid4(),
        )
    session.execute.assert_not_called()
