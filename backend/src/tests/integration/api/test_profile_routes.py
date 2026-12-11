import asyncio
from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

import pytest
from httpx import AsyncClient

from conf import settings
from core.database import get_session_factory
from models.card_tag import CardTag
from models.catalog_item import CatalogProvider
from models.film import Film
from models.film_actor import FilmActor
from models.person import Person
from models.user_card import UserCard
from models.user_card_category import UserCardCategory
from tests.auth.telegram_init_data import build_init_data
from tests.support.user_card_category import ensure_default_category


async def _login(async_client: AsyncClient, telegram_user_id: int) -> dict[str, object]:
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=telegram_user_id)
    r = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert r.status_code == 200
    return r.json()


async def _seed_movie_card(
    *,
    user_id: UUID,
    kinopoisk_id: int,
    title: str,
    year: int | None,
    rating: float,
    company: str,
    mood_before: str = 'relax',
    mood_after: str,
    tags: list[str],
    category_id: int | None = None,
    is_planned: bool = False,
    completed_at: datetime | None = None,
    primary_director_kinopoisk_id: int | None = None,
    primary_director_name: str | None = None,
    primary_director_poster_url: str | None = None,
    franchise_key: str | None = None,
    genres: list[str] | None = None,
    countries: list[str] | None = None,
) -> int:
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=kinopoisk_id,
            title=title,
            year=year,
            poster_url='https://example.com/poster.jpg',
            genres=genres or [],
            countries=countries or [],
            primary_director_kinopoisk_id=primary_director_kinopoisk_id,
            primary_director_name=primary_director_name,
            primary_director_poster_url=primary_director_poster_url,
            franchise_key=franchise_key,
        )
        session.add(film)
        await session.flush()
        cat_id = (
            category_id
            if category_id is not None
            else await ensure_default_category(session, user_id)
        )
        card = UserCard(
            user_id=user_id,
            film_id=film.id,
            category_id=cat_id,
            provider=CatalogProvider.kinopoisk,
            external_id=str(kinopoisk_id),
            rating=rating,
            company=company,
            mood_before=mood_before,
            mood_after=mood_after,
            is_planned=is_planned,
            completed_at=completed_at,
        )
        session.add(card)
        await session.flush()
        for tag in tags:
            session.add(CardTag(card_id=card.id, tag=tag))
        await session.commit()
        return card.id


async def _seed_null_film_movie_card(
    *,
    user_id: UUID,
    rating: float,
    company: str = 'alone',
    mood_after: str = 'enjoyed',
) -> int:
    session_factory = get_session_factory()
    async with session_factory() as session:
        cat_id = await ensure_default_category(session, user_id)
        card = UserCard(
            user_id=user_id,
            film_id=None,
            category_id=cat_id,
            provider=CatalogProvider.kinopoisk,
            external_id='legacy-null-film',
            rating=rating,
            company=company,
            mood_before='relax',
            mood_after=mood_after,
            is_planned=False,
        )
        session.add(card)
        await session.commit()
        return card.id


@pytest.mark.asyncio
async def test_my_profile_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get('/api/me/profile')
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_my_profile_returns_slug_and_counts(async_client: AsyncClient) -> None:
    data = await _login(async_client, telegram_user_id=502)
    r = await async_client.get('/api/me/profile')
    assert r.status_code == 200
    body = r.json()
    assert body['id'] == data['id']
    assert body['profile_slug']
    assert body['profile_slug'].startswith('u')
    assert body['cards_count'] == 0
    assert body['favorites_count'] == 0
    assert body['watchlist_count'] == 0
    assert body['friends_count'] == 0
    assert body['followers_count'] == 0
    assert body['following_count'] == 0


@pytest.mark.asyncio
async def test_app_bootstrap_returns_profile_and_feed_page(async_client: AsyncClient) -> None:
    data = await _login(async_client, telegram_user_id=503)
    user_id = UUID(str(data['id']))

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=503001,
        title='Bootstrap Film',
        year=2020,
        rating=8.5,
        company='alone',
        mood_after='inspired',
        tags=['bootstrap'],
        completed_at=datetime.now(tz=UTC),
    )

    r = await async_client.get('/api/me/bootstrap?feed_limit=5')
    assert r.status_code == 200
    body = r.json()
    assert body['profile']['id'] == data['id']
    assert body['profile']['profile_slug'].startswith('u')
    feed = body['feed_for_you']
    assert isinstance(feed['items'], list)
    assert feed['next_cursor'] is None or isinstance(feed['next_cursor'], str)
    card_items = [it for it in feed['items'] if it.get('kind') == 'movie_card']
    assert len(card_items) >= 1


@pytest.mark.asyncio
async def test_profile_cards_count_excludes_planned_cards(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=52130)
    user_id = UUID(str(me['id']))
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5213001,
        title='Rated film',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        is_planned=False,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5213002,
        title='Planned film',
        year=2024,
        rating=0.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        is_planned=True,
    )

    mine = await async_client.get('/api/me/profile')
    assert mine.status_code == 200
    assert mine.json()['cards_count'] == 1

    public = await async_client.get(f'/api/users/{user_id}')
    assert public.status_code == 200
    assert public.json()['cards_count'] == 1


@pytest.mark.asyncio
async def test_patch_my_profile_text_fields(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=503)
    r = await async_client.patch(
        '/api/me/profile',
        json={'display_name': '  Киноценз  ', 'bio': 'Люблю артхаус '},
    )
    assert r.status_code == 200
    assert r.json()['display_name'] == 'Киноценз'
    assert r.json()['bio'] == 'Люблю артхаус'

    cleared = await async_client.patch(
        '/api/me/profile',
        json={'display_name': None, 'bio': None},
    )
    assert cleared.status_code == 200
    assert cleared.json()['display_name'] is None
    assert cleared.json()['bio'] is None


@pytest.mark.asyncio
async def test_patch_my_profile_rejects_unknown_field(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=508)
    r = await async_client.patch('/api/me/profile', json={'hacker_field': 'x'})
    assert r.status_code == 422


@pytest.mark.asyncio
async def test_public_profile_by_id(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=509)
    await _login(async_client, telegram_user_id=510)

    by_id = await async_client.get(f'/api/users/{me["id"]}')
    assert by_id.status_code == 200
    assert by_id.json()['profile_slug']
    assert 'telegram_user_id' not in by_id.json()


@pytest.mark.asyncio
async def test_public_profile_unknown_returns_404(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=511)
    r = await async_client.get(f'/api/users/{uuid4()}')
    assert r.status_code == 404


@pytest.mark.asyncio
async def test_public_profile_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get(f'/api/users/{uuid4()}')
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_list_user_cards_empty(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=512)
    r = await async_client.get(f'/api/users/{me["id"]}/cards')
    assert r.status_code == 200
    data = r.json()
    assert data['items'] == []
    assert data['next_cursor'] is None


@pytest.mark.asyncio
async def test_list_user_cards_unknown_user(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=513)
    r = await async_client.get(f'/api/users/{uuid4()}/cards')
    assert r.status_code == 404


@pytest.mark.asyncio
async def test_create_subscription_and_list_following(async_client: AsyncClient) -> None:
    target = await _login(async_client, telegram_user_id=514)
    target_before = await async_client.get('/api/me/profile')
    assert target_before.json()['followers_count'] == 0
    assert target_before.json()['following_count'] == 0

    follower = await _login(async_client, telegram_user_id=515)

    create = await async_client.post(f'/api/users/{target["id"]}/subscriptions')
    assert create.status_code == 204

    me_profile = await async_client.get('/api/me/profile')
    assert me_profile.status_code == 200
    assert me_profile.json()['following_count'] == 1
    assert me_profile.json()['followers_count'] == 0

    await _login(async_client, telegram_user_id=514)
    target_after = await async_client.get('/api/me/profile')
    assert target_after.json()['followers_count'] == 1
    assert target_after.json()['following_count'] == 0

    pub = await async_client.get(f'/api/users/{target["id"]}')
    assert pub.status_code == 200
    assert pub.json()['followers_count'] == 1
    assert pub.json()['following_count'] == 0

    await _login(async_client, telegram_user_id=515)
    pub_follower = await async_client.get(f'/api/users/{follower["id"]}')
    assert pub_follower.json()['following_count'] == 1
    assert pub_follower.json()['followers_count'] == 0

    listed = await async_client.get(
        f'/api/users/{target["id"]}/subscriptions',
        params={'type': 'followers'},
    )
    assert listed.status_code == 200
    assert len(listed.json()['items']) == 1
    assert listed.json()['items'][0]['relation_type'] == 'follower'


@pytest.mark.asyncio
async def test_create_subscription_duplicate_returns_409(async_client: AsyncClient) -> None:
    target = await _login(async_client, telegram_user_id=516)
    await _login(async_client, telegram_user_id=517)

    first = await async_client.post(f'/api/users/{target["id"]}/subscriptions')
    assert first.status_code == 204

    second = await async_client.post(f'/api/users/{target["id"]}/subscriptions')
    assert second.status_code == 409


@pytest.mark.asyncio
async def test_create_subscription_to_self_returns_422(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=518)
    r = await async_client.post(f'/api/users/{me["id"]}/subscriptions')
    assert r.status_code == 422


@pytest.mark.asyncio
async def test_delete_subscription(async_client: AsyncClient) -> None:
    target = await _login(async_client, telegram_user_id=519)
    await _login(async_client, telegram_user_id=520)

    create = await async_client.post(f'/api/users/{target["id"]}/subscriptions')
    assert create.status_code == 204

    delete = await async_client.delete(f'/api/users/{target["id"]}/subscriptions')
    assert delete.status_code == 204

    listed = await async_client.get(
        f'/api/users/{target["id"]}/subscriptions',
        params={'type': 'followers'},
    )
    assert listed.status_code == 200
    assert listed.json()['items'] == []


@pytest.mark.asyncio
async def test_list_subscriptions_by_type_and_both(async_client: AsyncClient) -> None:
    u1 = await _login(async_client, telegram_user_id=521)
    u2 = await _login(async_client, telegram_user_id=522)
    u3 = await _login(async_client, telegram_user_id=523)

    # u3 follows u1
    r1 = await async_client.post(f'/api/users/{u1["id"]}/subscriptions')
    assert r1.status_code == 204

    # u3 follows u2
    r2 = await async_client.post(f'/api/users/{u2["id"]}/subscriptions')
    assert r2.status_code == 204

    # u1 follows u3 (mutual relation between u1 and u3)
    await _login(async_client, telegram_user_id=521)
    r3 = await async_client.post(f'/api/users/{u3["id"]}/subscriptions')
    assert r3.status_code == 204

    await _login(async_client, telegram_user_id=522)

    followers = await async_client.get(
        f'/api/users/{u1["id"]}/subscriptions',
        params={'type': 'followers'},
    )
    assert followers.status_code == 200
    assert {item['id'] for item in followers.json()['items']} == {u3['id']}
    assert {item['relation_type'] for item in followers.json()['items']} == {'follower'}

    following = await async_client.get(
        f'/api/users/{u3["id"]}/subscriptions',
        params={'type': 'following'},
    )
    assert following.status_code == 200
    assert {item['id'] for item in following.json()['items']} == {u1['id'], u2['id']}
    assert {item['relation_type'] for item in following.json()['items']} == {'following'}

    both = await async_client.get(
        f'/api/users/{u3["id"]}/subscriptions',
        params={'type': 'both'},
    )
    assert both.status_code == 200
    both_items = both.json()['items']
    assert {(item['id'], item['relation_type']) for item in both_items} == {
        (u1['id'], 'follower'),
        (u1['id'], 'following'),
        (u2['id'], 'following'),
    }


@pytest.mark.asyncio
async def test_subscriptions_unknown_user_returns_404(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=524)
    r = await async_client.get(
        f'/api/users/{uuid4()}/subscriptions',
        params={'type': 'both'},
    )
    assert r.status_code == 404


@pytest.mark.asyncio
async def test_subscriptions_require_auth(async_client: AsyncClient) -> None:
    r = await async_client.get(
        f'/api/users/{uuid4()}/subscriptions',
        params={'type': 'followers'},
    )
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_user_stats_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get(f'/api/users/{uuid4()}/stats')
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_user_stats_unknown_user_returns_404(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=525)
    r = await async_client.get(f'/api/users/{uuid4()}/stats')
    assert r.status_code == 404


async def _seed_user_stats_shelf_ids(user_id: UUID, peer_id: UUID) -> tuple[int, int, int, int]:
    session_factory = get_session_factory()
    async with session_factory() as session:
        art = UserCardCategory(user_id=user_id, name='Артхаус')
        block = UserCardCategory(user_id=user_id, name='Блокбастеры')
        session.add(art)
        session.add(block)
        await session.flush()
        art_id, block_id = art.id, block.id
        default_id = await ensure_default_category(session, user_id)
        foreign_cat_id = await ensure_default_category(session, peer_id)
        await session.commit()
    return art_id, block_id, default_id, foreign_cat_id


async def _seed_user_stats_movie_cards(
    *,
    user_id: UUID,
    art_id: int,
    block_id: int,
    default_id: int,
    foreign_cat_id: int,
) -> None:
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200001,
        title='Фильм A',
        year=2024,
        rating=10.0,
        company='alone',
        mood_after='cried',
        tags=['Шедевр', 'Ноланомания'],
        category_id=art_id,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200002,
        title='Фильм B',
        year=2023,
        rating=9.0,
        company='friends',
        mood_after='laughed',
        tags=['Шедевр'],
        category_id=art_id,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200003,
        title='Фильм C',
        year=2023,
        rating=9.0,
        company='friends',
        mood_after='laughed',
        tags=['Эпик'],
        category_id=block_id,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200004,
        title='Фильм D',
        year=2021,
        rating=7.0,
        company='partner',
        mood_after='enjoyed',
        tags=['Яркий'],
        category_id=block_id,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200005,
        title='Фильм E',
        year=2020,
        rating=7.0,
        company='partner',
        mood_after='wasted_time',
        tags=['Фемповестка'],
        category_id=default_id,
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=200006,
        title='Фильм F',
        year=2010,
        rating=1.0,
        company='alone',
        mood_after='cried',
        tags=[],
        category_id=foreign_cat_id,
    )


def _assert_distribution_counts(
    items: list[dict[str, object]],
    *,
    key: str,
    expected: dict[object, int],
) -> None:
    assert {item[key] for item in items} == set(expected)
    assert {item[key]: item['count'] for item in items} == expected


def _assert_titles(items: list[dict[str, object]], expected: list[str]) -> None:
    assert [item['film_title'] for item in items] == expected


def _assert_category_distribution(
    items: list[dict[str, object]],
    expected: dict[tuple[int | None, str], int],
) -> None:
    assert sum(item['count'] for item in items) == sum(expected.values())
    assert {(item['category_id'], item['name']): item['count'] for item in items} == expected


@pytest.mark.asyncio
async def test_user_stats_aggregates(async_client: AsyncClient) -> None:
    peer = await _login(async_client, telegram_user_id=528)
    peer_id = UUID(str(peer['id']))
    me = await _login(async_client, telegram_user_id=526)
    user_id = UUID(str(me['id']))

    art_id, block_id, default_id, foreign_cat_id = await _seed_user_stats_shelf_ids(
        user_id, peer_id
    )

    await _seed_user_stats_movie_cards(
        user_id=user_id,
        art_id=art_id,
        block_id=block_id,
        default_id=default_id,
        foreign_cat_id=foreign_cat_id,
    )

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    body = r.json()

    assert body['total_movies'] == 6
    assert body['average_rating'] == 7.2

    _assert_distribution_counts(
        body['rating_distribution'],
        key='rating',
        expected={10: 1, 9: 2, 7: 2, 1: 1},
    )
    _assert_distribution_counts(
        body['year_distribution'],
        key='year',
        expected={2024: 1, 2023: 2, 2021: 1, 2020: 1, 2010: 1},
    )
    assert 'rated_year_distribution' in body
    assert isinstance(body['rated_year_distribution'], list)
    assert sum(item['count'] for item in body['rated_year_distribution']) == 6
    _assert_distribution_counts(
        body['popular_tags'],
        key='tag',
        expected={'Шедевр': 2, 'Ноланомания': 1, 'Эпик': 1, 'Яркий': 1, 'Фемповестка': 1},
    )
    _assert_distribution_counts(
        body['watch_with_distribution'],
        key='value',
        expected={'alone': 2, 'friends': 2, 'partner': 2},
    )
    _assert_distribution_counts(
        body['mood_after_distribution'],
        key='value',
        expected={'cried': 2, 'laughed': 2, 'enjoyed': 1, 'wasted_time': 1},
    )

    _assert_titles(
        body['top_movies'],
        ['Фильм A', 'Фильм B', 'Фильм C', 'Фильм D', 'Фильм E'],
    )
    _assert_titles(
        body['worst_movies'],
        ['Фильм F', 'Фильм D', 'Фильм E', 'Фильм B', 'Фильм C'],
    )

    _assert_category_distribution(
        body['category_distribution'],
        {
            (art_id, 'Артхаус'): 2,
            (block_id, 'Блокбастеры'): 2,
            (default_id, 'Фильмы'): 1,
            (None, 'Без полки'): 1,
        },
    )

    tag_taste = {item['tag']: item for item in body['tag_taste']}
    assert tag_taste == {
        'Шедевр': {'tag': 'Шедевр', 'count': 2, 'average_rating': 9.5},
        'Ноланомания': {'tag': 'Ноланомания', 'count': 1, 'average_rating': 10.0},
        'Эпик': {'tag': 'Эпик', 'count': 1, 'average_rating': 9.0},
        'Яркий': {'tag': 'Яркий', 'count': 1, 'average_rating': 7.0},
        'Фемповестка': {'tag': 'Фемповестка', 'count': 1, 'average_rating': 7.0},
    }

    insights = body['insights']
    assert insights['dominant_company'] == 'alone'
    assert insights['dominant_mood_after'] == 'cried'
    assert insights['top_tag'] == 'Шедевр'
    assert insights['activity_total_180d'] >= 0
    assert 'unique_actors_count' not in insights

    social = body['social']
    assert social['mutual_subscriptions_count'] == 0
    assert social['taste_peers'] == []

    contrast = body['rating_contrast']
    assert contrast['compared_count'] == 0
    assert contrast['avg_delta_kinopoisk'] is None
    assert contrast['avg_delta_imdb'] is None
    assert contrast['biggest_gap'] is None
    assert contrast['agreement_percent'] == 0
    assert contrast['contrarian_count'] == 0
    assert contrast['kinopoisk_compared_count'] == 0
    assert contrast['imdb_compared_count'] == 0
    assert contrast['kinopoisk_higher_count'] == 0
    assert contrast['kinopoisk_lower_count'] == 0
    assert contrast['kinopoisk_biggest_positive'] is None
    assert contrast['kinopoisk_biggest_negative'] is None


@pytest.mark.asyncio
async def test_user_stats_rating_contrast_with_external_ratings(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5291)
    user_id = UUID(str(me['id']))
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=529101,
            title='Contrast Film',
            year=2020,
            poster_url='https://example.com/poster.jpg',
            genres=[],
            rating_kinopoisk=6.0,
            rating_imdb=7.0,
        )
        session.add(film)
        await session.flush()
        cat_id = await ensure_default_category(session, user_id)
        session.add(
            UserCard(
                user_id=user_id,
                film_id=film.id,
                category_id=cat_id,
                provider=CatalogProvider.kinopoisk,
                external_id='529101',
                rating=9.0,
                company='alone',
                mood_before='relax',
                mood_after='enjoyed',
                is_planned=False,
            ),
        )
        await session.commit()

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    contrast = r.json()['rating_contrast']
    assert contrast['compared_count'] == 1
    assert contrast['kinopoisk_compared_count'] == 1
    assert contrast['kinopoisk_higher_count'] == 1
    assert contrast['imdb_compared_count'] == 1
    assert contrast['imdb_higher_count'] == 1
    assert contrast['avg_delta_kinopoisk'] == 3.0
    assert contrast['avg_delta_imdb'] == 2.0
    assert contrast['agreement_percent'] == 0
    assert contrast['contrarian_count'] == 0
    assert contrast['biggest_gap']['gap'] == 3.0
    assert contrast['kinopoisk_biggest_positive']['delta'] == 3.0
    assert contrast['imdb_biggest_positive']['delta'] == 2.0


@pytest.mark.asyncio
async def test_user_stats_director_and_franchise_distribution(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=5290)
    user_id = UUID(str(me['id']))
    franchise_key = 'kp_franchise:301'

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=301,
        title='Matrix',
        year=1999,
        rating=9.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        primary_director_kinopoisk_id=525,
        primary_director_name='Кристофер Нолан',
        primary_director_poster_url='https://example.com/nolan.jpg',
        franchise_key=franchise_key,
    )
    for idx in range(2):
        await _seed_movie_card(
            user_id=user_id,
            kinopoisk_id=5290002 + idx,
            title=f'Nolan film {idx + 2}',
            year=2020 + idx,
            rating=8.0,
            company='alone',
            mood_after='enjoyed',
            tags=[],
            primary_director_kinopoisk_id=525,
            primary_director_name='Кристофер Нолан',
            franchise_key=franchise_key if idx == 0 else None,
        )
    for idx in range(2):
        await _seed_movie_card(
            user_id=user_id,
            kinopoisk_id=5290101 + idx,
            title=f'Anderson film {idx + 1}',
            year=2015 + idx,
            rating=7.0,
            company='alone',
            mood_after='enjoyed',
            tags=[],
            primary_director_kinopoisk_id=594,
            primary_director_name='Wes Anderson',
        )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5290201,
        title='No metadata',
        year=2010,
        rating=6.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
    )

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    body = r.json()

    assert body['director_distribution'] == [
        {
            'kinopoisk_id': 525,
            'name': 'Кристофер Нолан',
            'poster_url': 'https://example.com/nolan.jpg',
            'count': 3,
        },
        {
            'kinopoisk_id': 594,
            'name': 'Wes Anderson',
            'poster_url': None,
            'count': 2,
        },
    ]
    assert body['franchise_distribution'] == [
        {'franchise_key': franchise_key, 'label': 'Matrix', 'count': 2},
    ]

    insights = body['insights']
    assert insights['top_director_kinopoisk_id'] == 525
    assert insights['top_director_name'] == 'Кристофер Нолан'
    assert insights['top_director_count'] == 3
    assert insights['top_franchise_key'] == franchise_key
    assert insights['top_franchise_label'] == 'Matrix'
    assert insights['top_franchise_count'] == 2
    assert 'unique_directors_count' not in insights
    assert 'unique_actors_count' not in insights


@pytest.mark.asyncio
async def test_user_stats_actor_distribution_capped_at_twenty(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=5291)
    user_id = UUID(str(me['id']))
    top_actor_kinopoisk_id = 5291001
    top_actor_name = 'Top Actor'

    session_factory = get_session_factory()
    async with session_factory() as session:
        top_person = Person(
            kinopoisk_id=top_actor_kinopoisk_id,
            name=top_actor_name,
            poster_url='https://example.com/top-actor.jpg',
        )
        session.add(top_person)
        await session.flush()
        cat_id = await ensure_default_category(session, user_id)

        for idx in range(25):
            film = Film(
                kinopoisk_id=5291100 + idx,
                title=f'Top actor film {idx + 1}',
                year=2020,
                poster_url='https://example.com/poster.jpg',
                genres=[],
                countries=[],
            )
            session.add(film)
            await session.flush()
            session.add(FilmActor(film_id=film.id, person_id=top_person.id, billing_order=1))
            session.add(
                UserCard(
                    user_id=user_id,
                    film_id=film.id,
                    category_id=cat_id,
                    provider=CatalogProvider.kinopoisk,
                    external_id=str(film.kinopoisk_id),
                    rating=8.0,
                    company='alone',
                    mood_before='relax',
                    mood_after='enjoyed',
                    is_planned=False,
                )
            )

        for idx in range(24):
            person = Person(
                kinopoisk_id=5291200 + idx,
                name=f'Supporting Actor {idx + 1:02d}',
                poster_url=None,
            )
            session.add(person)
            await session.flush()
            film = Film(
                kinopoisk_id=5291300 + idx,
                title=f'Supporting film {idx + 1}',
                year=2019,
                poster_url='https://example.com/poster.jpg',
                genres=[],
                countries=[],
            )
            session.add(film)
            await session.flush()
            session.add(FilmActor(film_id=film.id, person_id=person.id, billing_order=1))
            session.add(
                UserCard(
                    user_id=user_id,
                    film_id=film.id,
                    category_id=cat_id,
                    provider=CatalogProvider.kinopoisk,
                    external_id=str(film.kinopoisk_id),
                    rating=7.0,
                    company='alone',
                    mood_before='relax',
                    mood_after='enjoyed',
                    is_planned=False,
                )
            )

        await session.commit()

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    body = r.json()

    assert len(body['actor_distribution']) == 20
    assert body['actor_distribution'][0] == {
        'kinopoisk_id': top_actor_kinopoisk_id,
        'name': top_actor_name,
        'poster_url': 'https://example.com/top-actor.jpg',
        'count': 25,
    }

    insights = body['insights']
    assert insights['top_actor_kinopoisk_id'] == top_actor_kinopoisk_id
    assert insights['top_actor_name'] == top_actor_name
    assert insights['top_actor_count'] == 25
    assert 'unique_actors_count' not in insights


@pytest.mark.asyncio
async def test_user_stats_director_distribution_capped_at_twenty(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=5292)
    user_id = UUID(str(me['id']))
    top_director_kinopoisk_id = 5292001
    top_director_name = 'Top Director'
    top_director_poster_url = 'https://example.com/top-director.jpg'

    session_factory = get_session_factory()
    async with session_factory() as session:
        cat_id = await ensure_default_category(session, user_id)

        for idx in range(25):
            film = Film(
                kinopoisk_id=5292100 + idx,
                title=f'Top director film {idx + 1}',
                year=2020,
                poster_url='https://example.com/poster.jpg',
                genres=[],
                countries=[],
                primary_director_kinopoisk_id=top_director_kinopoisk_id,
                primary_director_name=top_director_name,
                primary_director_poster_url=top_director_poster_url,
            )
            session.add(film)
            await session.flush()
            session.add(
                UserCard(
                    user_id=user_id,
                    film_id=film.id,
                    category_id=cat_id,
                    provider=CatalogProvider.kinopoisk,
                    external_id=str(film.kinopoisk_id),
                    rating=8.0,
                    company='alone',
                    mood_before='relax',
                    mood_after='enjoyed',
                    is_planned=False,
                )
            )

        for idx in range(24):
            film = Film(
                kinopoisk_id=5292200 + idx,
                title=f'Supporting director film {idx + 1}',
                year=2019,
                poster_url='https://example.com/poster.jpg',
                genres=[],
                countries=[],
                primary_director_kinopoisk_id=5292300 + idx,
                primary_director_name=f'Supporting Director {idx + 1:02d}',
            )
            session.add(film)
            await session.flush()
            session.add(
                UserCard(
                    user_id=user_id,
                    film_id=film.id,
                    category_id=cat_id,
                    provider=CatalogProvider.kinopoisk,
                    external_id=str(film.kinopoisk_id),
                    rating=7.0,
                    company='alone',
                    mood_before='relax',
                    mood_after='enjoyed',
                    is_planned=False,
                )
            )

        await session.commit()

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    body = r.json()

    assert len(body['director_distribution']) == 20
    assert body['director_distribution'][0] == {
        'kinopoisk_id': top_director_kinopoisk_id,
        'name': top_director_name,
        'poster_url': top_director_poster_url,
        'count': 25,
    }

    insights = body['insights']
    assert insights['top_director_kinopoisk_id'] == top_director_kinopoisk_id
    assert insights['top_director_name'] == top_director_name
    assert insights['top_director_count'] == 25
    assert 'unique_directors_count' not in insights


@pytest.mark.asyncio
async def test_user_stats_activity_heatmap_excludes_planned_cards(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=5270)
    user_id = UUID(str(me['id']))
    today = datetime.now(tz=UTC).date()
    yesterday = today - timedelta(days=1)

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5270001,
        title='Completed today',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5270002,
        title='Completed yesterday',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(yesterday, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5270003,
        title='Planned later',
        year=2024,
        rating=0.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        is_planned=True,
        completed_at=None,
    )

    r = await async_client.get(f'/api/users/{user_id}/stats')
    assert r.status_code == 200
    body = r.json()
    assert body['total_movies'] == 2
    assert 'activity_distribution' in body
    assert 'activity_start' in body
    assert 'activity_end' in body
    start = datetime.fromisoformat(body['activity_start']).date()
    end = datetime.fromisoformat(body['activity_end']).date()
    assert end == today
    assert (end - start).days == 29

    by_day = {item['date']: item['count'] for item in body['activity_distribution']}
    assert by_day.get(str(today)) == 1
    assert by_day.get(str(yesterday)) == 1
    assert sum(by_day.values()) == 2


@pytest.mark.asyncio
async def test_user_stats_activity_heatmap_filters_by_shelf(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5271)
    user_id = UUID(str(me['id']))
    today = datetime.now(tz=UTC).date()

    art = await async_client.post('/api/me/card-categories', json={'name': 'HeatmapShelf'})
    assert art.status_code == 200
    shelf_id = art.json()['id']

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5271001,
        title='On shelf',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        category_id=shelf_id,
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5271002,
        title='Default shelf',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )

    all_activity = await async_client.get(f'/api/users/{user_id}/stats')
    assert all_activity.status_code == 200
    assert sum(item['count'] for item in all_activity.json()['activity_distribution']) == 2

    filtered = await async_client.get(
        f'/api/users/{user_id}/stats',
        params={'activity_category_id': shelf_id},
    )
    assert filtered.status_code == 200
    filtered_body = filtered.json()
    assert len(filtered_body['activity_distribution']) == 1
    assert filtered_body['activity_distribution'][0]['count'] == 1
    assert filtered_body['total_movies'] == 2


@pytest.mark.asyncio
async def test_user_activity_heatmap_excludes_planned_cards(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=5272)
    user_id = UUID(str(me['id']))
    today = datetime.now(tz=UTC).date()
    yesterday = today - timedelta(days=1)

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5272001,
        title='Completed today',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5272002,
        title='Completed yesterday',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(yesterday, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5272003,
        title='Planned later',
        year=2024,
        rating=0.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        is_planned=True,
        completed_at=None,
    )

    r = await async_client.get(f'/api/users/{user_id}/activity-heatmap')
    assert r.status_code == 200
    body = r.json()
    assert 'total_movies' not in body
    assert 'rating_contrast' not in body
    assert 'social' not in body
    assert isinstance(body['category_distribution'], list)
    assert 'activity_distribution' in body
    assert 'activity_start' in body
    assert 'activity_end' in body
    start = datetime.fromisoformat(body['activity_start']).date()
    end = datetime.fromisoformat(body['activity_end']).date()
    assert end == today
    assert (end - start).days == 29

    by_day = {item['date']: item['count'] for item in body['activity_distribution']}
    assert by_day.get(str(today)) == 1
    assert by_day.get(str(yesterday)) == 1
    assert sum(by_day.values()) == 2


@pytest.mark.asyncio
async def test_user_activity_heatmap_filters_by_shelf(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5273)
    user_id = UUID(str(me['id']))
    today = datetime.now(tz=UTC).date()

    art = await async_client.post('/api/me/card-categories', json={'name': 'HeatmapShelf'})
    assert art.status_code == 200
    shelf_id = art.json()['id']

    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5273001,
        title='On shelf',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        category_id=shelf_id,
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5273002,
        title='Default shelf',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )

    all_activity = await async_client.get(f'/api/users/{user_id}/activity-heatmap')
    assert all_activity.status_code == 200
    assert sum(item['count'] for item in all_activity.json()['activity_distribution']) == 2

    filtered = await async_client.get(
        f'/api/users/{user_id}/activity-heatmap',
        params={'activity_category_id': shelf_id},
    )
    assert filtered.status_code == 200
    filtered_body = filtered.json()
    assert len(filtered_body['activity_distribution']) == 1
    assert filtered_body['activity_distribution'][0]['count'] == 1

    invalid = await async_client.get(
        f'/api/users/{user_id}/activity-heatmap',
        params={'activity_category_id': 9999999},
    )
    assert invalid.status_code == 422
    assert invalid.json()['detail'] == 'invalid category for user'


async def _seed_movie_card_for_film(
    *,
    user_id: UUID,
    film_id: int,
    kinopoisk_id: int,
    rating: float,
    company: str = 'alone',
    mood_after: str = 'enjoyed',
    tags: list[str] | None = None,
) -> int:
    session_factory = get_session_factory()
    async with session_factory() as session:
        cat_id = await ensure_default_category(session, user_id)
        card = UserCard(
            user_id=user_id,
            film_id=film_id,
            category_id=cat_id,
            provider=CatalogProvider.kinopoisk,
            external_id=str(kinopoisk_id),
            rating=rating,
            company=company,
            mood_before='relax',
            mood_after=mood_after,
            is_planned=False,
        )
        session.add(card)
        await session.flush()
        for tag in tags or []:
            session.add(CardTag(card_id=card.id, tag=tag))
        await session.commit()
        return card.id


async def _create_shared_film(*, kinopoisk_id: int, title: str, year: int) -> int:
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=kinopoisk_id,
            title=title,
            year=year,
            poster_url='https://example.com/poster.jpg',
            genres=[],
        )
        session.add(film)
        await session.commit()
        await session.refresh(film)
        return int(film.id)


@pytest.mark.asyncio
async def test_user_stats_social_insights(async_client: AsyncClient) -> None:
    owner = await _login(async_client, telegram_user_id=5290)
    owner_id = UUID(str(owner['id']))

    peer_high = await _login(async_client, telegram_user_id=5291)
    peer_low = await _login(async_client, telegram_user_id=5292)
    peer_none = await _login(async_client, telegram_user_id=5293)

    film_alpha_id = await _create_shared_film(kinopoisk_id=5290001, title='Shared Alpha', year=2024)
    film_beta_id = await _create_shared_film(kinopoisk_id=5290002, title='Shared Beta', year=2023)
    film_owner_only_id = await _create_shared_film(
        kinopoisk_id=5290003, title='Owner Only', year=2022
    )
    film_peer_extra_id = await _create_shared_film(
        kinopoisk_id=5290100, title='Peer Extra', year=2020
    )

    await _seed_movie_card_for_film(
        user_id=owner_id,
        film_id=film_alpha_id,
        kinopoisk_id=5290001,
        rating=9.0,
        tags=['alpha'],
    )
    await _seed_movie_card_for_film(
        user_id=owner_id,
        film_id=film_beta_id,
        kinopoisk_id=5290002,
        rating=8.0,
        tags=['beta'],
    )
    await _seed_movie_card_for_film(
        user_id=owner_id,
        film_id=film_owner_only_id,
        kinopoisk_id=5290003,
        rating=7.0,
        tags=['gamma'],
    )
    await _seed_null_film_movie_card(
        user_id=owner_id,
        rating=6.5,
        company='alone',
        mood_after='enjoyed',
    )

    peer_high_id = UUID(str(peer_high['id']))
    await _seed_movie_card_for_film(
        user_id=peer_high_id,
        film_id=film_alpha_id,
        kinopoisk_id=5290001,
        rating=10.0,
        tags=['alpha'],
    )
    await _seed_movie_card_for_film(
        user_id=peer_high_id,
        film_id=film_beta_id,
        kinopoisk_id=5290002,
        rating=8.5,
        tags=['beta'],
    )
    await _seed_movie_card_for_film(
        user_id=peer_high_id,
        film_id=film_peer_extra_id,
        kinopoisk_id=5290100,
        rating=6.0,
        tags=['extra'],
    )

    await _seed_movie_card_for_film(
        user_id=UUID(str(peer_low['id'])),
        film_id=film_alpha_id,
        kinopoisk_id=5290001,
        rating=5.0,
        tags=['alpha'],
    )
    await _seed_movie_card_for_film(
        user_id=UUID(str(peer_low['id'])),
        film_id=film_beta_id,
        kinopoisk_id=5290004,
        rating=4.0,
        tags=['beta'],
    )
    await _seed_movie_card_for_film(
        user_id=UUID(str(peer_low['id'])),
        film_id=film_owner_only_id,
        kinopoisk_id=5290005,
        rating=6.0,
        tags=['gamma'],
    )

    await _login(async_client, telegram_user_id=5291)
    assert (await async_client.post(f'/api/users/{owner_id}/subscriptions')).status_code == 204
    await _login(async_client, telegram_user_id=5290)
    assert (
        await async_client.post(f'/api/users/{peer_high["id"]}/subscriptions')
    ).status_code == 204

    await _login(async_client, telegram_user_id=5292)
    assert (await async_client.post(f'/api/users/{owner_id}/subscriptions')).status_code == 204

    await _login(async_client, telegram_user_id=5293)
    assert (await async_client.post(f'/api/users/{owner_id}/subscriptions')).status_code == 204

    await _login(async_client, telegram_user_id=5290)
    r = await async_client.get(f'/api/users/{owner_id}/stats')
    assert r.status_code == 200
    body = r.json()

    assert body['social']['mutual_subscriptions_count'] == 1
    peers = body['social']['taste_peers']
    assert len(peers) == 2
    assert peers[0]['score_v2'] >= peers[1]['score_v2']
    by_id = {p['id']: p for p in peers}
    assert peer_high['id'] in by_id
    assert peer_low['id'] in by_id
    high = by_id[peer_high['id']]
    assert high['shared_films_count'] == 2
    assert high['similarity_score'] == round(2 / (3 + 3 - 2), 3)
    assert high['score_v2'] >= 0
    assert high['breakdown']['shared_titles'] >= 0
    low = by_id[peer_low['id']]
    assert low['shared_films_count'] == 3
    assert peer_none['id'] not in by_id


@pytest.mark.asyncio
async def test_list_user_cards_filter_by_completed_on(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5272)
    user_id = UUID(str(me['id']))
    today = datetime.now(tz=UTC).date()
    yesterday = today - timedelta(days=1)

    c_today = await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5272001,
        title='Today card',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(today, datetime.min.time(), tzinfo=UTC),
    )
    await _seed_movie_card(
        user_id=user_id,
        kinopoisk_id=5272002,
        title='Yesterday card',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=datetime.combine(yesterday, datetime.min.time(), tzinfo=UTC),
    )

    r = await async_client.get(
        f'/api/users/{user_id}/cards',
        params={'completed_on': str(today), 'limit': 50},
    )
    assert r.status_code == 200
    assert [item['id'] for item in r.json()['items']] == [c_today]


@pytest.mark.asyncio
async def test_favorites_count_and_favorites_only_list(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=9604)
    uid = UUID(str(me['id']))
    card_early = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=300001,
        title='Early fav',
        year=2020,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
    )
    card_late = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=300002,
        title='Late fav',
        year=2021,
        rating=7.5,
        company='alone',
        mood_after='enjoyed',
        tags=[],
    )

    p1 = await async_client.patch(f'/api/cards/{card_early}', json={'is_favorite': True})
    assert p1.status_code == 200
    await asyncio.sleep(0.02)
    p2 = await async_client.patch(f'/api/cards/{card_late}', json={'is_favorite': True})
    assert p2.status_code == 200

    prof = await async_client.get('/api/me/profile')
    assert prof.status_code == 200
    assert prof.json()['favorites_count'] == 2

    pub = await async_client.get(f'/api/users/{me["id"]}')
    assert pub.status_code == 200
    assert pub.json()['favorites_count'] == 2

    fav = await async_client.get(f'/api/users/{me["id"]}/cards', params={'favorites_only': True})
    assert fav.status_code == 200
    body = fav.json()
    assert [it['id'] for it in body['items']] == [card_late, card_early]
    assert all(it['is_favorite'] for it in body['items'])

    all_cards = await async_client.get(f'/api/users/{me["id"]}/cards')
    assert all_cards.status_code == 200
    fav_ids = {it['id']: it['is_favorite'] for it in all_cards.json()['items']}
    assert fav_ids[card_early] is True
    assert fav_ids[card_late] is True


@pytest.mark.asyncio
async def test_my_movie_card_tags_stats(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5199)
    uid = UUID(str(me['id']))

    await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5199001,
        title='A',
        year=2020,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=['alpha', 'beta'],
    )
    await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5199002,
        title='B',
        year=2021,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=['alpha', 'gamma'],
    )
    await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5199003,
        title='C',
        year=2022,
        rating=6.0,
        company='alone',
        mood_after='enjoyed',
        tags=['alpha'],
    )

    r = await async_client.get('/api/me/movie-card-tags')
    assert r.status_code == 200
    items = r.json()['items']
    assert [x['tag'] for x in items] == ['alpha', 'beta', 'gamma']
    assert next(x for x in items if x['tag'] == 'alpha')['use_count'] == 3
    assert next(x for x in items if x['tag'] == 'beta')['use_count'] == 1


@pytest.mark.asyncio
async def test_list_user_movie_card_tags_public(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=5201)
    target = await _login(async_client, telegram_user_id=5202)
    uid = UUID(str(target['id']))

    await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5202001,
        title='T1',
        year=2020,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=['zeta', 'omega'],
    )

    r = await async_client.get(f'/api/users/{uid}/movie-card-tags')
    assert r.status_code == 200
    items = r.json()['items']
    assert {x['tag'] for x in items} == {'zeta', 'omega'}


@pytest.mark.asyncio
async def test_list_user_movie_card_tags_unknown_user(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=5203)
    r = await async_client.get(f'/api/users/{uuid4()}/movie-card-tags')
    assert r.status_code == 404


@pytest.mark.asyncio
async def test_list_user_cards_sort_and_filters(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=5204)
    target = await _login(async_client, telegram_user_id=5205)
    uid = UUID(str(target['id']))

    c_high = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5205001,
        title='High',
        year=2024,
        rating=9.0,
        company='friends',
        mood_before='laugh',
        mood_after='laughed',
        tags=['shared', 'cinema'],
    )
    c_mid = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5205002,
        title='Mid',
        year=2023,
        rating=5.0,
        company='alone',
        mood_before='relax',
        mood_after='enjoyed',
        tags=['shared'],
    )
    _c_low = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5205003,
        title='Low',
        year=1999,
        rating=2.0,
        company='partner',
        mood_before='thrill',
        mood_after='tense',
        tags=['other'],
    )

    r_desc = await async_client.get(
        f'/api/users/{uid}/cards', params={'sort': 'rating_desc', 'limit': 10}
    )
    assert r_desc.status_code == 200
    ids_desc = [x['id'] for x in r_desc.json()['items']]
    assert ids_desc[0] == c_high
    assert c_mid in ids_desc

    r_tag = await async_client.get(
        f'/api/users/{uid}/cards',
        params=[('tag', 'shared'), ('tag', 'cinema')],
    )
    assert r_tag.status_code == 200
    assert [x['id'] for x in r_tag.json()['items']] == [c_high]

    r_year = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'year_min': 2020, 'year_max': 2024, 'sort': 'rating_asc'},
    )
    assert r_year.status_code == 200
    titles = [x['film_title'] for x in r_year.json()['items']]
    assert 'Mid' in titles
    assert 'High' in titles
    assert 'Low' not in titles

    r_mood = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'mood_before': 'laugh', 'mood_after': 'laughed'},
    )
    assert r_mood.status_code == 200
    assert [x['id'] for x in r_mood.json()['items']] == [c_high]

    r_co = await async_client.get(f'/api/users/{uid}/cards', params={'company': 'alone'})
    assert r_co.status_code == 200
    assert {x['id'] for x in r_co.json()['items']} == {c_mid}


@pytest.mark.asyncio
async def test_list_user_cards_invalid_year_range(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5206)
    r = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'year_min': 2020, 'year_max': 2010},
    )
    assert r.status_code == 422


@pytest.mark.asyncio
async def test_list_user_cards_film_title_substring(async_client: AsyncClient) -> None:
    me = await _login(async_client, telegram_user_id=5210)
    uid = UUID(str(me['id']))
    c_matrix = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5210001,
        title='The Matrix Reloaded',
        year=2003,
        rating=8.0,
        company='alone',
        mood_before='relax',
        mood_after='enjoyed',
        tags=[],
    )
    await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5210002,
        title='Something Else',
        year=2001,
        rating=7.0,
        company='alone',
        mood_before='relax',
        mood_after='enjoyed',
        tags=[],
    )
    r = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'film_title': 'MATRIX'},
    )
    assert r.status_code == 200
    assert [x['id'] for x in r.json()['items']] == [c_matrix]

    r_empty = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'film_title': 'zz_no_such_title'},
    )
    assert r_empty.status_code == 200
    assert r_empty.json()['items'] == []


@pytest.mark.asyncio
async def test_list_user_cards_rating_pagination_cursor(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=5207)
    target = await _login(async_client, telegram_user_id=5208)
    uid = UUID(str(target['id']))

    for i, rating in enumerate([10.0, 9.0, 8.0, 7.0]):
        await _seed_movie_card(
            user_id=uid,
            kinopoisk_id=5208000 + i,
            title=f'R{i}',
            year=2020,
            rating=rating,
            company='alone',
            mood_after='enjoyed',
            tags=[],
        )

    first = await async_client.get(
        f'/api/users/{uid}/cards', params={'sort': 'rating_desc', 'limit': 2}
    )
    assert first.status_code == 200
    body1 = first.json()
    assert len(body1['items']) == 2
    assert body1['next_cursor'] is not None

    second = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'sort': 'rating_desc', 'limit': 2, 'cursor': body1['next_cursor']},
    )
    assert second.status_code == 200
    ids_page1 = {x['id'] for x in body1['items']}
    ids_page2 = {x['id'] for x in second.json()['items']}
    assert ids_page1.isdisjoint(ids_page2)


@pytest.mark.asyncio
async def test_list_user_cards_filter_by_category_id(async_client: AsyncClient) -> None:
    from tests.integration.api.test_cards_routes import _create_film as create_film

    me = await _login(async_client, telegram_user_id=5209)
    new_cat = await async_client.post('/api/me/card-categories', json={'name': 'ShelfAnime'})
    assert new_cat.status_code == 200
    anime_id = new_cat.json()['id']

    f1 = await create_film(kinopoisk_id=5209001)
    f2 = await create_film(kinopoisk_id=5209002)
    r1 = await async_client.post(
        '/api/cards',
        json={
            'film_id': f1.id,
            'kinopoisk_id': f1.kinopoisk_id,
            'genres': [],
            'rating': 7.0,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
        },
    )
    assert r1.status_code == 200
    r2 = await async_client.post(
        '/api/cards',
        json={
            'film_id': f2.id,
            'kinopoisk_id': f2.kinopoisk_id,
            'genres': [],
            'rating': 8.0,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
            'category_id': anime_id,
        },
    )
    assert r2.status_code == 200

    all_cards = await async_client.get(f'/api/users/{me["id"]}/cards', params={'limit': 50})
    assert all_cards.status_code == 200
    assert len(all_cards.json()['items']) == 2

    filtered = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'category_id': anime_id, 'limit': 50},
    )
    assert filtered.status_code == 200
    items = filtered.json()['items']
    assert len(items) == 1
    assert items[0]['id'] == r2.json()['id']
    assert items[0]['category']['id'] == anime_id

    bad = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'category_id': 9_999_888, 'limit': 10},
    )
    assert bad.status_code == 422


@pytest.mark.asyncio
async def test_public_user_card_categories_requires_auth(async_client: AsyncClient) -> None:
    r = await async_client.get(f'/api/users/{uuid4()}/card-categories')
    assert r.status_code == 401


@pytest.mark.asyncio
async def test_public_user_card_categories_404_unknown_user(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=5230)
    r = await async_client.get(f'/api/users/{uuid4()}/card-categories')
    assert r.status_code == 404
    assert r.json()['detail'] == 'user not found'


@pytest.mark.asyncio
async def test_public_user_card_categories_returns_owner_shelves(async_client: AsyncClient) -> None:
    owner = await _login(async_client, telegram_user_id=5231)
    created = await async_client.post('/api/me/card-categories', json={'name': 'ShelfZeta'})
    assert created.status_code == 200
    shelf_zeta_id = created.json()['id']

    viewer = await _login(async_client, telegram_user_id=5232)

    assert viewer['id'] != owner['id']

    r = await async_client.get(f'/api/users/{owner["id"]}/card-categories')
    assert r.status_code == 200
    body = r.json()
    ids = [row['id'] for row in body['items']]
    names = [row['name'] for row in body['items']]
    assert shelf_zeta_id in ids
    assert 'ShelfZeta' in names
    assert names == sorted(names, key=str.casefold)


@pytest.mark.asyncio
async def test_public_user_card_categories_lists_committed_shelves(
    async_client: AsyncClient,
) -> None:
    """Публичный список видит полки, зафиксированные в БД (POST /me/card-categories коммитит)."""
    me = await _login(async_client, telegram_user_id=5234)
    created = await async_client.post('/api/me/card-categories', json={'name': 'ShelfCommitted'})
    assert created.status_code == 200
    shelf_id = created.json()['id']

    via_public = await async_client.get(f'/api/users/{me["id"]}/card-categories')
    assert via_public.status_code == 200
    ids = {row['id'] for row in via_public.json()['items']}
    assert shelf_id in ids


async def _post_rated_card(
    async_client: AsyncClient,
    *,
    film_id: int,
    kinopoisk_id: int,
    rating: float,
) -> int:
    r = await async_client.post(
        '/api/cards',
        json={
            'film_id': film_id,
            'kinopoisk_id': kinopoisk_id,
            'genres': [],
            'rating': rating,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
        },
    )
    assert r.status_code == 200
    return int(r.json()['id'])


@pytest.mark.asyncio
async def test_list_user_cards_recent_orders_by_completed_at_not_id(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=52120)
    uid = UUID(str(me['id']))
    now = datetime.now(tz=UTC)
    older_id = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5212001,
        title='Older id newer completed',
        year=2024,
        rating=8.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=now,
    )
    newer_id = await _seed_movie_card(
        user_id=uid,
        kinopoisk_id=5212002,
        title='Newer id older completed',
        year=2024,
        rating=7.0,
        company='alone',
        mood_after='enjoyed',
        tags=[],
        completed_at=now - timedelta(days=1),
    )
    assert newer_id > older_id

    r = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'sort': 'recent', 'limit': 10},
    )
    assert r.status_code == 200
    assert r.json()['items'][0]['id'] == older_id


@pytest.mark.asyncio
async def test_list_user_cards_recent_later_to_rated_surfaces(
    async_client: AsyncClient,
) -> None:
    from tests.integration.api.test_cards_routes import _create_film as create_film

    me = await _login(async_client, telegram_user_id=52121)
    film_a = await create_film(kinopoisk_id=5212101, title='Film A later')
    film_b = await create_film(kinopoisk_id=5212102, title='Film B rated')

    watchlist = await async_client.post('/api/me/watchlist', json={'film_id': film_a.id})
    assert watchlist.status_code == 201
    planned = await async_client.get(f'/api/me/planned-card?film_id={film_a.id}')
    assert planned.status_code == 200
    planned_id = planned.json()['user_card_id']

    await _post_rated_card(
        async_client,
        film_id=film_b.id,
        kinopoisk_id=film_b.kinopoisk_id,
        rating=8.0,
    )

    upgraded = await async_client.post(
        '/api/cards',
        json={
            'film_id': film_a.id,
            'kinopoisk_id': film_a.kinopoisk_id,
            'genres': [],
            'rating': 9.0,
            'company': 'alone',
            'mood_before': 'relax',
            'mood_after': 'enjoyed',
            'custom_tags': [],
        },
    )
    assert upgraded.status_code == 200
    assert upgraded.json()['id'] == planned_id

    listed = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'sort': 'recent', 'limit': 10},
    )
    assert listed.status_code == 200
    assert listed.json()['items'][0]['id'] == planned_id


@pytest.mark.asyncio
async def test_list_user_cards_recent_rating_patch_does_not_bump(
    async_client: AsyncClient,
) -> None:
    from tests.integration.api.test_cards_routes import _create_film as create_film

    me = await _login(async_client, telegram_user_id=52122)
    film_a = await create_film(kinopoisk_id=5212201, title='Patch rating A')
    film_b = await create_film(kinopoisk_id=5212202, title='Patch rating B')
    card_a = await _post_rated_card(
        async_client,
        film_id=film_a.id,
        kinopoisk_id=film_a.kinopoisk_id,
        rating=7.0,
    )
    card_b = await _post_rated_card(
        async_client,
        film_id=film_b.id,
        kinopoisk_id=film_b.kinopoisk_id,
        rating=8.0,
    )

    patched = await async_client.patch(f'/api/cards/{card_a}', json={'rating': 10.0})
    assert patched.status_code == 200

    listed = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'sort': 'recent', 'limit': 10},
    )
    assert listed.status_code == 200
    assert listed.json()['items'][0]['id'] == card_b


@pytest.mark.asyncio
async def test_list_user_cards_recent_favorite_patch_does_not_bump(
    async_client: AsyncClient,
) -> None:
    from tests.integration.api.test_cards_routes import _create_film as create_film

    me = await _login(async_client, telegram_user_id=52123)
    film_a = await create_film(kinopoisk_id=5212301, title='Patch fav A')
    film_b = await create_film(kinopoisk_id=5212302, title='Patch fav B')
    card_a = await _post_rated_card(
        async_client,
        film_id=film_a.id,
        kinopoisk_id=film_a.kinopoisk_id,
        rating=7.0,
    )
    card_b = await _post_rated_card(
        async_client,
        film_id=film_b.id,
        kinopoisk_id=film_b.kinopoisk_id,
        rating=8.0,
    )

    patched = await async_client.patch(f'/api/cards/{card_a}', json={'is_favorite': True})
    assert patched.status_code == 200

    listed = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'sort': 'recent', 'limit': 10},
    )
    assert listed.status_code == 200
    assert listed.json()['items'][0]['id'] == card_b


@pytest.mark.asyncio
async def test_list_user_cards_recent_rejects_numeric_cursor(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=52124)
    r = await async_client.get(
        f'/api/users/{me["id"]}/cards',
        params={'sort': 'recent', 'cursor': '12345'},
    )
    assert r.status_code == 422
    assert r.json()['detail'] == 'invalid cursor'


@pytest.mark.asyncio
async def test_list_user_cards_recent_pagination_cursor(
    async_client: AsyncClient,
) -> None:
    me = await _login(async_client, telegram_user_id=52125)
    uid = UUID(str(me['id']))
    now = datetime.now(tz=UTC)
    for i in range(3):
        await _seed_movie_card(
            user_id=uid,
            kinopoisk_id=5212501 + i,
            title=f'Recent page {i}',
            year=2024,
            rating=8.0,
            company='alone',
            mood_after='enjoyed',
            tags=[],
            completed_at=now - timedelta(days=i),
        )

    first = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'sort': 'recent', 'limit': 2},
    )
    assert first.status_code == 200
    body1 = first.json()
    assert len(body1['items']) == 2
    assert body1['next_cursor'] is not None
    assert body1['next_cursor'].startswith('rec1.')

    second = await async_client.get(
        f'/api/users/{uid}/cards',
        params={'sort': 'recent', 'limit': 2, 'cursor': body1['next_cursor']},
    )
    assert second.status_code == 200
    ids_page1 = {item['id'] for item in body1['items']}
    ids_page2 = {item['id'] for item in second.json()['items']}
    assert ids_page2
    assert ids_page1.isdisjoint(ids_page2)
