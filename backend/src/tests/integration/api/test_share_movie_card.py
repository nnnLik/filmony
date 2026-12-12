"""POST /api/cards/{id}/share — только подписчики автора, очередь Celery."""

from __future__ import annotations

from unittest.mock import MagicMock
from uuid import UUID

import pytest
from httpx import AsyncClient

from celery_app import app as celery_app_instance
from tests.integration.api.test_profile_routes import _login, _seed_movie_card


@pytest.mark.asyncio
async def test_share_movie_card_queues_tasks_for_followers(
    async_client: AsyncClient, monkeypatch: pytest.MonkeyPatch
) -> None:
    mock_delay = MagicMock()
    share_task = celery_app_instance.tasks['tasks.telegram_engagement.deliver_shared_movie_card']
    monkeypatch.setattr(share_task, 'delay', mock_delay)

    owner = await _login(async_client, telegram_user_id=90101)
    follower = await _login(async_client, telegram_user_id=90102)

    await async_client.post(f'/api/users/{owner["id"]}/subscriptions')

    await _login(async_client, telegram_user_id=90101)

    card_id = await _seed_movie_card(
        user_id=UUID(str(owner['id'])),
        kinopoisk_id=901010,
        title='Share Test Film',
        year=2020,
        rating=8.5,
        company='friends',
        mood_after='enjoyed',
        tags=['инди'],
    )

    res = await async_client.post(
        f'/api/cards/{card_id}/share',
        json={'recipient_user_ids': [follower['id']]},
    )
    assert res.status_code == 200
    assert res.json()['queued'] == 1

    mock_delay.assert_called_once_with(
        actor_user_id=str(owner['id']),
        card_id=card_id,
        recipient_user_id=str(follower['id']),
        share_comment='',
    )


@pytest.mark.asyncio
async def test_share_movie_card_passes_comment_to_telegram_task(
    async_client: AsyncClient, monkeypatch: pytest.MonkeyPatch
) -> None:
    mock_delay = MagicMock()
    share_task = celery_app_instance.tasks['tasks.telegram_engagement.deliver_shared_movie_card']
    monkeypatch.setattr(share_task, 'delay', mock_delay)

    owner = await _login(async_client, telegram_user_id=90111)
    follower = await _login(async_client, telegram_user_id=90112)

    await async_client.post(f'/api/users/{owner["id"]}/subscriptions')

    await _login(async_client, telegram_user_id=90111)

    card_id = await _seed_movie_card(
        user_id=UUID(str(owner['id'])),
        kinopoisk_id=901110,
        title='Comment Share Film',
        year=2021,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
    )

    res = await async_client.post(
        f'/api/cards/{card_id}/share',
        json={'recipient_user_ids': [follower['id']], 'share_comment': '  Смотрите, это шедевр!  '},
    )
    assert res.status_code == 200
    mock_delay.assert_called_once_with(
        actor_user_id=str(owner['id']),
        card_id=card_id,
        recipient_user_id=str(follower['id']),
        share_comment='Смотрите, это шедевр!',
    )


@pytest.mark.asyncio
async def test_share_movie_card_rejects_unknown_recipient(async_client: AsyncClient) -> None:
    from uuid import uuid4

    owner = await _login(async_client, telegram_user_id=90103)
    await _login(async_client, telegram_user_id=90104)

    await _login(async_client, telegram_user_id=90103)

    card_id = await _seed_movie_card(
        user_id=UUID(str(owner['id'])),
        kinopoisk_id=901030,
        title='Another Film',
        year=2019,
        rating=7.0,
        company='alone',
        mood_after='tense',
        tags=[],
    )

    res = await async_client.post(
        f'/api/cards/{card_id}/share',
        json={'recipient_user_ids': [str(uuid4())]},
    )
    assert res.status_code == 422
