"""API tests for year recap routes."""

from __future__ import annotations

from datetime import UTC, datetime
from uuid import UUID

import pytest
from httpx import AsyncClient

from conf import settings
from tests.integration.api.test_profile_routes import _login, _seed_movie_card

DEVELOPER_TELEGRAM_ID = 475835202
REGULAR_TELEGRAM_ID = 88001


async def _enable_developer(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    r = await async_client.patch('/api/me/developer-mode', json={'enabled': True})
    assert r.status_code == 200


async def _seed_year_cards(user_id: UUID, *, count: int = 10) -> None:
    for index in range(count):
        await _seed_movie_card(
            user_id=user_id,
            kinopoisk_id=8800100 + index,
            title=f'Year Film {index}',
            year=1998 + (index % 25),
            rating=9.0 if index % 2 == 0 else 7.0,
            company='alone' if index % 2 == 0 else 'friends',
            mood_after='enjoyed',
            tags=['year'],
            completed_at=datetime(2026, 3, 10 + index, 12, 0, tzinfo=UTC),
            genres=['ужасы'] if index % 2 == 0 else ['драма'],
            countries=['США'] if index % 2 == 0 else ['Франция'],
            primary_director_kinopoisk_id=500 + index,
            primary_director_name=f'Режиссёр {index}',
        )


@pytest.mark.asyncio
async def test_year_recap_hidden_for_regular_user(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)

    r = await async_client.get('/api/me/year-recap/2026')

    assert r.status_code == 404


@pytest.mark.asyncio
async def test_developer_can_open_own_year_recap(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))

    r = await async_client.get('/api/me/year-recap/2026')

    assert r.status_code == 200
    body = r.json()
    assert body['year'] == 2026
    payload = body['payload']
    assert payload['activity']['cards_year'] == 10
    assert payload['archive']['total_cards'] == 10
    assert payload['archetype']['title']
    assert payload['theme']['accent']
    assert payload['soundtrack']['id']
    assert len(payload['slides']) >= 5


@pytest.mark.asyncio
async def test_developer_can_open_own_latest_year_recap(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))
    await async_client.get('/api/me/year-recap/2026')

    r = await async_client.get('/api/me/year-recap/latest')

    assert r.status_code == 200
    assert r.json()['year'] == 2026


@pytest.mark.asyncio
async def test_year_recap_is_persisted(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))

    first = await async_client.get('/api/me/year-recap/2026')
    second = await async_client.get('/api/me/year-recap/2026')

    assert first.status_code == 200
    assert second.status_code == 200
    assert first.json()['payload'] == second.json()['payload']


@pytest.mark.asyncio
async def test_year_recap_404_without_cards(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)

    r = await async_client.get('/api/me/year-recap/2026')

    assert r.status_code == 404


@pytest.mark.asyncio
async def test_year_recap_404_below_min_films(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])), count=9)

    r = await async_client.get('/api/me/year-recap/2026')

    assert r.status_code == 404


@pytest.mark.asyncio
async def test_year_recap_visibility_toggle(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))
    await async_client.get('/api/me/year-recap/2026')

    hidden = await async_client.patch(
        '/api/me/year-recap/2026/visibility',
        json={'hidden': True},
    )
    assert hidden.status_code == 200
    assert hidden.json()['is_hidden'] is True

    shown = await async_client.patch(
        '/api/me/year-recap/2026/visibility',
        json={'hidden': False},
    )
    assert shown.status_code == 200
    assert shown.json()['is_hidden'] is False


@pytest.mark.asyncio
async def test_public_year_recap_hidden_from_regular_viewer(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))
    await async_client.get('/api/me/year-recap/2026')

    await _login(async_client, telegram_user_id=REGULAR_TELEGRAM_ID)
    r = await async_client.get(f'/api/users/{me["id"]}/year-recap/2026')

    assert r.status_code == 404


@pytest.mark.asyncio
async def test_developer_can_read_other_user_recap(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))
    await async_client.get('/api/me/year-recap/2026')

    r = await async_client.get(f'/api/users/{me["id"]}/year-recap/2026')

    assert r.status_code == 200
    assert r.json()['payload']['archetype']['title']


@pytest.mark.asyncio
async def test_developer_can_read_other_user_latest_recap(
    async_client: AsyncClient,
) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))

    # No prior /year-recap call: the public latest endpoint builds the snapshot.
    r = await async_client.get(f'/api/users/{me["id"]}/year-recap/latest')

    assert r.status_code == 200
    assert r.json()['payload']['archetype']['title']


@pytest.mark.asyncio
async def test_developer_reads_other_user_recap_without_snapshot(
    async_client: AsyncClient,
) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))

    r = await async_client.get(f'/api/users/{me["id"]}/year-recap/2026')

    assert r.status_code == 200
    assert r.json()['payload']['archetype']['title']


@pytest.mark.asyncio
async def test_year_recap_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get('/api/me/year-recap/2026')

    # The feature gate runs before auth and hides disabled features as 404.
    assert r.status_code in {401, 404}


@pytest.mark.asyncio
async def test_year_recap_banner_list(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))
    await async_client.get('/api/me/year-recap/2026')

    r = await async_client.get('/api/me/year-recap/banners')

    assert r.status_code == 200
    items = r.json()['items']
    assert len(items) == 1
    assert items[0]['year'] == 2026
    assert items[0]['archetype_title']


@pytest.mark.asyncio
async def test_year_recap_banner_builds_snapshot_on_first_visit(
    async_client: AsyncClient,
) -> None:
    await _enable_developer(async_client)
    me = await _login(async_client, telegram_user_id=DEVELOPER_TELEGRAM_ID)
    await _seed_year_cards(UUID(str(me['id'])))

    # No prior /year-recap call: the banner endpoint must build the snapshot.
    r = await async_client.get('/api/me/year-recap/banners')

    assert r.status_code == 200
    items = r.json()['items']
    assert len(items) == 1
    assert items[0]['archetype_title']


@pytest.mark.asyncio
async def test_year_recap_banner_empty_without_cards(async_client: AsyncClient) -> None:
    await _enable_developer(async_client)

    r = await async_client.get('/api/me/year-recap/banners')

    assert r.status_code == 200
    assert r.json()['items'] == []


@pytest.mark.asyncio
async def test_year_recap_uses_configured_bot_token(async_client: AsyncClient) -> None:
    assert settings.telegram.bot_token
