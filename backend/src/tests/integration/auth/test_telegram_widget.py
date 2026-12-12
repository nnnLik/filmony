import pytest
from httpx import AsyncClient

from conf import settings
from tests.auth.telegram_init_data import build_init_data
from tests.auth.telegram_login_widget import build_login_widget_fields
from tests.support.taste_quiz_helpers import create_user


@pytest.mark.asyncio
async def test_auth_telegram_widget_ok_gate_pending(async_client: AsyncClient) -> None:
    payload = build_login_widget_fields(
        bot_token=settings.telegram.bot_token,
        user_id=55,
        username='widget_user',
    )
    r = await async_client.post('/api/auth/telegram-widget', json=payload)
    assert r.status_code == 200
    data = r.json()
    assert data['account_kind'] == 'gate_pending'
    assert data['telegram_user_id'] == 55
    assert data['username'] == 'widget_user'
    assert data.get('access_token')
    assert data['id'] is None
    assert settings.auth_jwt.session_cookie_name in r.cookies

    status = await async_client.get('/api/gate/status')
    assert status.status_code == 200


@pytest.mark.asyncio
async def test_auth_telegram_widget_rejects_bad_hash(async_client: AsyncClient) -> None:
    payload = build_login_widget_fields(
        bot_token=settings.telegram.bot_token,
        user_id=56,
    )
    payload['hash'] = 'deadbeef'
    r = await async_client.post('/api/auth/telegram-widget', json=payload)
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_auth_telegram_widget_rejects_missing_hash(async_client: AsyncClient) -> None:
    payload = build_login_widget_fields(
        bot_token=settings.telegram.bot_token,
        user_id=57,
    )
    del payload['hash']
    r = await async_client.post('/api/auth/telegram-widget', json=payload)
    assert r.status_code == 422


@pytest.mark.asyncio
async def test_auth_telegram_widget_and_init_data_same_gate_row(async_client: AsyncClient) -> None:
    user_id = 58
    widget_payload = build_login_widget_fields(
        bot_token=settings.telegram.bot_token,
        user_id=user_id,
        username='same_user',
    )
    r1 = await async_client.post('/api/auth/telegram-widget', json=widget_payload)
    assert r1.status_code == 200
    assert r1.json()['account_kind'] == 'gate_pending'

    init = build_init_data(
        bot_token=settings.telegram.bot_token,
        user_id=user_id,
        username='same_user',
    )
    r2 = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r2.status_code == 200
    assert r2.json()['gate_request_id'] == r1.json()['gate_request_id']


@pytest.mark.asyncio
async def test_auth_telegram_widget_member_when_user_exists(async_client: AsyncClient) -> None:
    user_id = 59
    user = await create_user(telegram_user_id=user_id, slug='widget59')
    payload = build_login_widget_fields(
        bot_token=settings.telegram.bot_token,
        user_id=user_id,
        username='widget_member',
    )
    r = await async_client.post('/api/auth/telegram-widget', json=payload)
    assert r.status_code == 200
    data = r.json()
    assert data['account_kind'] == 'member'
    assert data['id'] == str(user.id)

    async_client.cookies.clear()
    me = await async_client.get(
        '/api/me',
        headers={'Authorization': f'Bearer {data["access_token"]}'},
    )
    assert me.status_code == 200
    assert me.json()['id'] == data['id']
