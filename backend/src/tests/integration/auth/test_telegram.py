import time

import pytest
from httpx import AsyncClient
from sqlalchemy import select

from conf import settings
from core.database import get_session_factory
from models.user import User
from tests.auth.telegram_init_data import build_init_data
from tests.support.member_auth import login_as_member
from tests.support.taste_quiz_helpers import create_user


@pytest.mark.asyncio
async def test_auth_telegram_rejects_bad_hash(async_client: AsyncClient) -> None:
    bad = 'auth_date=1&user=%7B%22id%22%3A1%7D&hash=deadbeef'
    r = await async_client.post('/api/auth/telegram', json={'initData': bad})
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_auth_telegram_rejects_expired_auth_date(async_client: AsyncClient) -> None:
    old = int(time.time()) - 200_000
    init = build_init_data(
        bot_token=settings.telegram.bot_token,
        user_id=7,
        auth_date=old,
    )
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_auth_telegram_ok_gate_pending_for_unknown_user(async_client: AsyncClient) -> None:
    init = build_init_data(
        bot_token=settings.telegram.bot_token,
        user_id=99,
        username='u99',
    )
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    data = r.json()
    assert data['account_kind'] == 'gate_pending'
    assert data['telegram_user_id'] == 99
    assert data['username'] == 'u99'
    assert data.get('access_token')
    assert data['id'] is None
    assert data['gate_request_id']
    assert settings.auth_jwt.session_cookie_name in r.cookies

    session_factory = get_session_factory()
    async with session_factory() as session:
        user = (
            await session.execute(select(User).where(User.telegram_user_id == 99))
        ).scalar_one_or_none()
        assert user is None

    me = await async_client.get('/api/me')
    assert me.status_code == 401


@pytest.mark.asyncio
async def test_me_with_bearer_without_cookie(async_client: AsyncClient) -> None:
    data = await login_as_member(async_client, telegram_user_id=88)
    token = data['access_token']
    async_client.cookies.clear()
    me = await async_client.get(
        '/api/me',
        headers={'Authorization': f'Bearer {token}'},
    )
    assert me.status_code == 200
    assert me.json()['telegram_user_id'] == 88


@pytest.mark.asyncio
async def test_me_without_cookie(async_client: AsyncClient) -> None:
    r = await async_client.get('/api/me')
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_auth_idempotent_gate_pending(async_client: AsyncClient) -> None:
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=100)
    r1 = await async_client.post('/api/auth/telegram', json={'initData': init})
    r2 = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r1.status_code == 200 and r2.status_code == 200
    assert r1.json()['gate_request_id'] == r2.json()['gate_request_id']


@pytest.mark.asyncio
async def test_auth_member_when_user_exists(async_client: AsyncClient) -> None:
    user = await create_user(telegram_user_id=102, slug='tg102')
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=102)
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    assert r.json()['account_kind'] == 'member'
    assert r.json()['id'] == str(user.id)


@pytest.mark.asyncio
async def test_logout(async_client: AsyncClient) -> None:
    await login_as_member(async_client, telegram_user_id=101)
    lo = await async_client.post('/api/auth/logout')
    assert lo.status_code == 200

    me = await async_client.get('/api/me')
    assert me.status_code == 401
