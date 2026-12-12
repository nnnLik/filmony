"""Helpers for integration tests that need a full member session."""

from __future__ import annotations

from httpx import AsyncClient

from conf import settings
from tests.auth.telegram_init_data import build_init_data
from tests.support.taste_quiz_helpers import create_user


async def login_as_member(async_client: AsyncClient, telegram_user_id: int) -> dict[str, object]:
    await create_user(telegram_user_id=telegram_user_id, slug=f'tg{telegram_user_id}')
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=telegram_user_id)
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    data = r.json()
    assert data['account_kind'] == 'member'
    assert data.get('id')
    return data
