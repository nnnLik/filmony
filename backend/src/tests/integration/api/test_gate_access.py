from __future__ import annotations

from unittest.mock import AsyncMock, patch
from uuid import UUID

import pytest
from httpx import AsyncClient
from sqlalchemy import select

from conf import settings
from const.developers import DEVELOPER_TELEGRAM_USER_IDS
from core.database import get_session_factory
from models.gate_access_request import GateAccessRequest
from models.user import User
from tests.auth.telegram_init_data import build_init_data
from tests.support.member_auth import login_as_member
from tests.support.taste_quiz_helpers import create_user


async def _gate_login(async_client: AsyncClient, telegram_user_id: int) -> dict[str, object]:
    init = build_init_data(
        bot_token=settings.telegram.bot_token,
        user_id=telegram_user_id,
        username=f'gate_{telegram_user_id}',
    )
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    data = r.json()
    assert data['account_kind'] == 'gate_pending'
    assert data['gate_request_id']
    assert data['id'] is None
    return data


@pytest.mark.asyncio
async def test_new_telegram_user_gets_gate_pending_without_user_row(
    async_client: AsyncClient,
) -> None:
    telegram_id = 88001
    data = await _gate_login(async_client, telegram_id)

    session_factory = get_session_factory()
    async with session_factory() as session:
        user = (
            await session.execute(select(User).where(User.telegram_user_id == telegram_id))
        ).scalar_one_or_none()
        assert user is None
        gate = (
            await session.execute(
                select(GateAccessRequest).where(
                    GateAccessRequest.id == UUID(str(data['gate_request_id'])),
                ),
            )
        ).scalar_one_or_none()
        assert gate is not None
        assert gate.telegram_user_id == telegram_id


@pytest.mark.asyncio
async def test_existing_user_auth_remains_member(async_client: AsyncClient) -> None:
    telegram_id = 88002
    user = await create_user(telegram_user_id=telegram_id, slug='member88002')
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=telegram_id)
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    body = r.json()
    assert body['account_kind'] == 'member'
    assert body['id'] == str(user.id)

    me = await async_client.get('/api/me')
    assert me.status_code == 200
    assert me.json()['id'] == str(user.id)


@pytest.mark.asyncio
async def test_gate_status_and_request_cool(async_client: AsyncClient) -> None:
    await _gate_login(async_client, telegram_user_id=88003)

    status = await async_client.get('/api/gate/status')
    assert status.status_code == 200
    assert status.json()['cool_requested_at'] is None

    cool = await async_client.post('/api/gate/request-cool')
    assert cool.status_code == 200
    assert cool.json()['cool_requested_at'] is not None

    again = await async_client.post('/api/gate/request-cool')
    assert again.status_code == 200
    assert again.json()['cool_requested_at'] == cool.json()['cool_requested_at']


@pytest.mark.asyncio
async def test_gate_token_cannot_access_member_me(async_client: AsyncClient) -> None:
    await _gate_login(async_client, telegram_user_id=88004)
    me = await async_client.get('/api/me')
    assert me.status_code == 401


@pytest.mark.asyncio
async def test_developer_lists_and_approves_gate_request(async_client: AsyncClient) -> None:
    pending_id = 88005
    gate_data = await _gate_login(async_client, pending_id)
    gate_uuid = UUID(str(gate_data['gate_request_id']))

    developer_tid = next(iter(DEVELOPER_TELEGRAM_USER_IDS))
    await create_user(telegram_user_id=developer_tid, slug='dev_gate_admin')
    dev_init = build_init_data(bot_token=settings.telegram.bot_token, user_id=developer_tid)
    dev_auth = await async_client.post('/api/auth/telegram', json={'initData': dev_init})
    assert dev_auth.status_code == 200
    assert dev_auth.json()['account_kind'] == 'member'

    listed = await async_client.get('/api/me/gate-access-requests')
    assert listed.status_code == 200
    ids = {item['id'] for item in listed.json()['items']}
    assert str(gate_uuid) in ids

    with patch(
        'services.gate.approve_gate_access_request.SendTelegramBotMessageService.send_photo_bytes',
        new_callable=AsyncMock,
    ) as send_photo:
        approved = await async_client.post(f'/api/me/gate-access-requests/{gate_uuid}/approve')
        assert approved.status_code == 200
        user_id = approved.json()['id']
        send_photo.assert_awaited_once()

    session_factory = get_session_factory()
    async with session_factory() as session:
        gate = await session.get(GateAccessRequest, gate_uuid)
        assert gate is None
        user = await session.get(User, UUID(user_id))
        assert user is not None
        assert user.telegram_user_id == pending_id


@pytest.mark.asyncio
async def test_non_developer_cannot_list_gate_requests(async_client: AsyncClient) -> None:
    await login_as_member(async_client, telegram_user_id=88006)
    r = await async_client.get('/api/me/gate-access-requests')
    assert r.status_code == 403


@pytest.mark.asyncio
async def test_subscriptions_create_and_delete_disabled(async_client: AsyncClient) -> None:
    target = await login_as_member(async_client, telegram_user_id=88007)
    await login_as_member(async_client, telegram_user_id=88008)

    create = await async_client.post(f'/api/users/{target["id"]}/subscriptions')
    assert create.status_code == 403
    assert create.json()['detail'] == 'subscriptions_disabled'

    delete = await async_client.delete(f'/api/users/{target["id"]}/subscriptions')
    assert delete.status_code == 403
    assert delete.json()['detail'] == 'subscriptions_disabled'
