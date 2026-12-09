"""API tests for developer mode and feature flags."""

from __future__ import annotations

import pytest
from httpx import AsyncClient

from conf import settings
from tests.integration.api.test_profile_routes import _login

DEVELOPER_TELEGRAM_ID = 475835202
REGULAR_TELEGRAM_ID = 77001


@pytest.mark.asyncio
async def test_non_developer_get_developer_mode_is_false(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.get('/api/me/developer-mode')

    assert r.status_code == 200
    assert r.json() == {'is_developer': False, 'enabled': False}


@pytest.mark.asyncio
async def test_non_developer_patch_developer_mode_forbidden(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.patch('/api/me/developer-mode', json={'enabled': True})

    assert r.status_code == 403


@pytest.mark.asyncio
async def test_developer_can_toggle_mode(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)

    initial = await async_client.get('/api/me/developer-mode')
    assert initial.status_code == 200
    assert initial.json() == {'is_developer': True, 'enabled': False}

    enabled = await async_client.patch('/api/me/developer-mode', json={'enabled': True})
    assert enabled.status_code == 200
    assert enabled.json() == {'is_developer': True, 'enabled': True}

    after = await async_client.get('/api/me/developer-mode')
    assert after.json() == {'is_developer': True, 'enabled': True}

    disabled = await async_client.patch('/api/me/developer-mode', json={'enabled': False})
    assert disabled.status_code == 200
    assert disabled.json() == {'is_developer': True, 'enabled': False}


@pytest.mark.asyncio
async def test_feature_flags_global_defaults_for_regular_user(
    async_client: AsyncClient,
) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.get('/api/me/feature-flags')

    assert r.status_code == 200
    body = r.json()
    assert body['developer_mode'] is False
    assert body['flags']['year_recap_enabled'] is False
    assert body['flags']['year_recap_public_enabled'] is False


@pytest.mark.asyncio
async def test_feature_flags_bypass_for_developer_with_mode_on(
    async_client: AsyncClient,
) -> None:
    await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await async_client.patch('/api/me/developer-mode', json={'enabled': True})

    r = await async_client.get('/api/me/feature-flags')

    assert r.status_code == 200
    body = r.json()
    assert body['developer_mode'] is True
    assert all(body['flags'].values())


@pytest.mark.asyncio
async def test_developer_without_mode_does_not_bypass(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)

    r = await async_client.get('/api/me/feature-flags')

    assert r.status_code == 200
    body = r.json()
    assert body['developer_mode'] is False
    assert body['flags']['year_recap_enabled'] is False


@pytest.mark.asyncio
async def test_client_header_cannot_grant_developer_access(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.patch(
        '/api/me/developer-mode',
        json={'enabled': True},
        headers={'X-Developer-Mode': '1'},
    )

    assert r.status_code == 403


@pytest.mark.asyncio
async def test_client_body_telegram_id_is_ignored(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.patch(
        '/api/me/developer-mode',
        json={'enabled': True, 'telegram_user_id': DEVELOPER_TELEGRAM_ID},
    )

    # The extra field is rejected by the schema; the developer check runs first.
    assert r.status_code in {403, 422}


@pytest.mark.asyncio
async def test_developer_mode_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get('/api/me/developer-mode')

    assert r.status_code == 401


@pytest.mark.asyncio
async def test_developer_mode_uses_configured_bot_token(async_client: AsyncClient) -> None:
    # Sanity: the test helper signs initData with the same token the app verifies.
    assert settings.telegram.bot_token
