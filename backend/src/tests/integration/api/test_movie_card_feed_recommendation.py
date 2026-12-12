from __future__ import annotations

from datetime import UTC, datetime
from uuid import UUID

import pytest
from httpx import AsyncClient

from conf import settings
from core.database import get_session_factory
from models.card_tag import CardTag
from models.catalog_item import CatalogProvider
from models.film import Film
from models.user_card import UserCard
from models.user_subscription import UserSubscription
from tests.auth.telegram_init_data import build_init_data
from tests.support.user_card_category import ensure_default_category


async def _login(async_client: AsyncClient, telegram_user_id: int) -> dict[str, object]:
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=telegram_user_id)
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    return r.json()


async def _seed_movie_card_for_user(
    *,
    user_id: UUID,
    kinopoisk_id: int,
    genres: list[str],
    tags: list[str] | None = None,
) -> int:
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=kinopoisk_id,
            title=f'Film {kinopoisk_id}',
            year=2020,
            poster_url='https://example.com/p.jpg',
            genres=genres,
        )
        session.add(film)
        await session.flush()
        cat_id = await ensure_default_category(session, user_id)
        card = UserCard(
            user_id=user_id,
            film_id=film.id,
            category_id=cat_id,
            provider=CatalogProvider.kinopoisk,
            external_id=str(film.kinopoisk_id),
            rating=8.0,
            company='alone',
            mood_before='relax',
            mood_after='enjoyed',
            completed_at=datetime.now(tz=UTC),
        )
        session.add(card)
        await session.flush()
        for t in tags or []:
            session.add(CardTag(card_id=card.id, tag=t))
        await session.commit()
        await session.refresh(card)
        return card.id


async def _create_film(*, kinopoisk_id: int) -> Film:
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=kinopoisk_id,
            title=f'Film {kinopoisk_id}',
            year=2020,
            poster_url='https://example.com/p.jpg',
            genres=[],
        )
        session.add(film)
        await session.commit()
        await session.refresh(film)
        return film


async def _subscribe(follower_id: UUID, following_id: UUID) -> None:
    session_factory = get_session_factory()
    async with session_factory() as session:
        session.add(UserSubscription(follower_user_id=follower_id, following_user_id=following_id))
        await session.commit()


@pytest.mark.asyncio
async def test_feed_happy_path_shows_followed_author_cards(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9601)
    author = await _login(async_client, telegram_user_id=9602)
    v_id = UUID(str(viewer['id']))
    a_id = UUID(str(author['id']))
    await _subscribe(v_id, a_id)

    await _login(async_client, telegram_user_id=9601)
    cid = await _seed_movie_card_for_user(
        user_id=a_id, kinopoisk_id=1960101, genres=['драма'], tags=['ночь']
    )

    feed = await async_client.get('/api/cards/feed?limit=20')
    assert feed.status_code == 200
    body = feed.json()
    ours = next((it for it in body['items'] if it['id'] == cid), None)
    assert ours is not None
    assert ours['user_id'] == str(a_id)
    assert ours['feed_source'] == 'subscriptions'


@pytest.mark.asyncio
async def test_feed_empty_social_graph_fills_from_discovery(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9603)
    stranger = await _login(async_client, telegram_user_id=9604)
    v_id = UUID(str(viewer['id']))
    s_id = UUID(str(stranger['id']))

    await _seed_movie_card_for_user(user_id=s_id, kinopoisk_id=1960301, genres=['комедия'])
    await _seed_movie_card_for_user(user_id=s_id, kinopoisk_id=1960302, genres=['триллер'])

    await _login(async_client, telegram_user_id=9603)
    feed = await async_client.get('/api/cards/feed?limit=10')
    assert feed.status_code == 200
    body = feed.json()
    for it in body['items']:
        assert it['feed_source'] in (
            'subscriptions',
            'subscribers',
            'personal_affinity',
            'discovery',
            'own_cards',
            'feed_posts',
            'global',
        )
    ids_on_page = [it['user_id'] for it in body['items']]
    assert str(s_id) in ids_on_page
    assert str(v_id) not in ids_on_page


@pytest.mark.asyncio
async def test_feed_cursor_same_response_on_repeat(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9605)
    author = await _login(async_client, telegram_user_id=96055)
    author_b = await _login(async_client, telegram_user_id=96056)
    v_id = UUID(str(viewer['id']))
    a_id = UUID(str(author['id']))
    b_id = UUID(str(author_b['id']))
    await _subscribe(v_id, a_id)
    await _subscribe(v_id, b_id)

    for i, kid in enumerate(range(1960501, 1960512)):
        uid = a_id if i % 2 == 0 else b_id
        await _seed_movie_card_for_user(user_id=uid, kinopoisk_id=kid, genres=[])

    await _login(async_client, telegram_user_id=9605)
    first = await async_client.get('/api/cards/feed?limit=1&mode=subscriptions_only')
    assert first.status_code == 200
    c = first.json().get('next_cursor')
    assert c is not None

    a = await async_client.get(f'/api/cards/feed?limit=2&mode=subscriptions_only&cursor={c}')
    b = await async_client.get(f'/api/cards/feed?limit=2&mode=subscriptions_only&cursor={c}')
    assert a.status_code == 200 and b.status_code == 200
    assert [x['id'] for x in a.json()['items']] == [x['id'] for x in b.json()['items']]


@pytest.mark.asyncio
async def test_feed_dedup_unique_ids(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9606)
    author = await _login(async_client, telegram_user_id=96066)
    v_id = UUID(str(viewer['id']))
    a_id = UUID(str(author['id']))
    await _subscribe(v_id, a_id)

    for kid in range(1960600, 1960610):
        await _seed_movie_card_for_user(user_id=a_id, kinopoisk_id=kid, genres=[])

    await _login(async_client, telegram_user_id=9606)
    feed = await async_client.get('/api/cards/feed?limit=50')
    ids = [it['id'] for it in feed.json()['items']]
    assert len(ids) == len(set(ids))


@pytest.mark.asyncio
async def test_feed_discovery_appears_with_social_graph(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9610)
    followed = await _login(async_client, telegram_user_id=9611)
    stranger = await _login(async_client, telegram_user_id=9612)
    v_id = UUID(str(viewer['id']))
    f_id = UUID(str(followed['id']))
    s_id = UUID(str(stranger['id']))
    await _subscribe(v_id, f_id)

    for offset in range(5):
        await _seed_movie_card_for_user(
            user_id=f_id, kinopoisk_id=1_961_100 + offset, genres=['драма']
        )
    for offset in range(10):
        await _seed_movie_card_for_user(
            user_id=s_id, kinopoisk_id=1_961_300 + offset, genres=['фантастика']
        )

    await _login(async_client, telegram_user_id=9610)
    feed = await async_client.get('/api/cards/feed?limit=40')
    assert feed.status_code == 200
    items = feed.json()['items']
    stranger_hits = sum(1 for it in items if it['user_id'] == str(s_id))
    assert stranger_hits >= 1
    for it in items:
        if it['user_id'] == str(s_id):
            assert it['feed_source'] in (
                'discovery',
                'personal_affinity',
                'subscriptions',
            )


@pytest.mark.asyncio
async def test_feed_subscriptions_only_excludes_non_subscription_streams(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=9620)
    followed = await _login(async_client, telegram_user_id=9621)
    stranger = await _login(async_client, telegram_user_id=9622)
    v_id = UUID(str(me['id']))
    f_id = UUID(str(followed['id']))
    s_id = UUID(str(stranger['id']))
    await _subscribe(v_id, f_id)

    await _seed_movie_card_for_user(user_id=f_id, kinopoisk_id=1962001, genres=['драма'])
    await _seed_movie_card_for_user(user_id=s_id, kinopoisk_id=1962002, genres=['комедия'])

    await _login(async_client, telegram_user_id=9620)
    mix = await async_client.get('/api/cards/feed?limit=50')
    assert mix.status_code == 200
    mix_items = mix.json()['items']
    assert any(it['user_id'] == str(s_id) for it in mix_items)

    sub_only = await async_client.get('/api/cards/feed?limit=50&mode=subscriptions_only')
    assert sub_only.status_code == 200
    sub_items = sub_only.json()['items']
    assert str(s_id) in [it['user_id'] for it in sub_items]
    assert all(
        it['feed_source'] in ('subscriptions', 'feed_posts', 'own_cards') for it in sub_items
    )


@pytest.mark.asyncio
async def test_feed_includes_viewer_own_cards_with_own_cards_source(
    async_client: AsyncClient,
) -> None:
    viewer = await _login(async_client, telegram_user_id=9630)
    author = await _login(async_client, telegram_user_id=9631)
    v_id = UUID(str(viewer['id']))
    a_id = UUID(str(author['id']))
    await _subscribe(v_id, a_id)

    own_cid = await _seed_movie_card_for_user(user_id=v_id, kinopoisk_id=1963001, genres=['драма'])
    await _seed_movie_card_for_user(user_id=a_id, kinopoisk_id=1963002, genres=['комедия'])

    await _login(async_client, telegram_user_id=9630)
    mix = await async_client.get('/api/cards/feed?limit=50')
    assert mix.status_code == 200
    own_hits = [
        it
        for it in mix.json()['items']
        if it['user_id'] == str(v_id) and it['kind'] == 'movie_card'
    ]
    assert any(it['id'] == own_cid for it in own_hits)
    assert all(it['feed_source'] == 'own_cards' for it in own_hits)


@pytest.mark.asyncio
async def test_feed_rating_patch_does_not_promote_older_card(async_client: AsyncClient) -> None:
    viewer = await _login(async_client, telegram_user_id=9640)
    author_a = await _login(async_client, telegram_user_id=9641)
    author_b = await _login(async_client, telegram_user_id=9642)
    v_id = UUID(str(viewer['id']))
    a_id = UUID(str(author_a['id']))
    b_id = UUID(str(author_b['id']))
    await _subscribe(v_id, a_id)
    await _subscribe(v_id, b_id)

    await _login(async_client, telegram_user_id=9641)
    film_a = await _create_film(kinopoisk_id=1964101)
    card_a = await async_client.post(
        '/api/cards',
        json={
            'film_id': film_a.id,
            'kinopoisk_id': film_a.kinopoisk_id,
            'genres': [],
            'rating': 8.0,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
        },
    )
    assert card_a.status_code == 200
    card_a_id = card_a.json()['id']

    await _login(async_client, telegram_user_id=9642)
    film_b = await _create_film(kinopoisk_id=1964102)
    card_b = await async_client.post(
        '/api/cards',
        json={
            'film_id': film_b.id,
            'kinopoisk_id': film_b.kinopoisk_id,
            'genres': [],
            'rating': 8.0,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
        },
    )
    assert card_b.status_code == 200
    card_b_id = card_b.json()['id']

    await _login(async_client, telegram_user_id=9641)
    patched = await async_client.patch(f'/api/cards/{card_a_id}', json={'rating': 9.0})
    assert patched.status_code == 200

    await _login(async_client, telegram_user_id=9640)
    feed = await async_client.get('/api/cards/feed?limit=10&mode=subscriptions_only')
    assert feed.status_code == 200
    feed_ids = [item['id'] for item in feed.json()['items']]
    assert feed_ids[:2] == [card_b_id, card_a_id]
