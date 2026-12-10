"""Integration tests for achievements v2: tiered unlocks, progress, rarity tiers, sharing."""

from __future__ import annotations

from uuid import UUID

import pytest
from httpx import AsyncClient
from sqlalchemy import select

from conf import settings
from const.achievements import rarity_tier_for_percent
from core.database import get_session_factory
from models.achievement import Achievement, AchievementKind
from models.card_enums import CardCompany, CardMoodAfter, CardMoodBefore
from models.feed_post import FeedPost
from models.film import Film
from models.user import User
from models.user_achievement import UserAchievement
from services.achievements.evaluate_achievements import EvaluateAchievementsService
from services.achievements.list_user_achievements import ListUserAchievementsService
from services.achievements.share_achievement import ShareAchievementService
from services.cards.create_user_card import CreateUserCardInput, CreateUserCardService
from tests.auth.telegram_init_data import build_init_data
from tests.support.user_card_category import ensure_default_category


async def _login(async_client: AsyncClient, telegram_user_id: int) -> UUID:
    init = build_init_data(bot_token=settings.telegram.bot_token, user_id=telegram_user_id)
    response = await async_client.post('/api/auth/telegram', json={'initData': init})
    assert response.status_code == 200
    return UUID(str(response.json()['id']))


async def _create_film(*, kinopoisk_id: int, title: str = 'Film') -> Film:
    session_factory = get_session_factory()
    async with session_factory() as session:
        film = Film(
            kinopoisk_id=kinopoisk_id,
            title=title,
            year=2001,
            poster_url='https://example.com/p.jpg',
            genres=['драма'],
            countries=['France'],
        )
        session.add(film)
        await session.commit()
        await session.refresh(film)
        return film


async def _seed_achievement(
    *,
    slug: str,
    family_slug: str,
    tier: int,
    target_value: int,
    progress_metric: str,
    kind: AchievementKind = AchievementKind.milestone,
) -> Achievement:
    session_factory = get_session_factory()
    async with session_factory() as session:
        achievement = Achievement(
            slug=slug,
            kind=kind,
            family_slug=family_slug,
            tier=tier,
            target_value=target_value,
            progress_metric=progress_metric,
            sort_order=tier,
            title=f'Achievement {slug}',
            description='Test achievement',
        )
        session.add(achievement)
        await session.commit()
        await session.refresh(achievement)
        return achievement


def _card_payload(*, film_id: int, kinopoisk_id: int) -> CreateUserCardInput:
    return CreateUserCardInput(
        rating=8.0,
        company=CardCompany.alone,
        mood_before=CardMoodBefore.relax,
        mood_after=CardMoodAfter.enjoyed,
        custom_tags=[],
        watch_note='',
        film_id=film_id,
        kinopoisk_id=kinopoisk_id,
        genres=['драма'],
    )


async def _rate_film(user_id: UUID, film: Film) -> None:
    session_factory = get_session_factory()
    async with session_factory() as session:
        await ensure_default_category(session, user_id)
        await CreateUserCardService(session).execute(
            user_id,
            _card_payload(film_id=film.id, kinopoisk_id=film.kinopoisk_id),
        )


async def _unlocked_slugs(user_id: UUID) -> set[str]:
    session_factory = get_session_factory()
    async with session_factory() as session:
        rows = (
            (
                await session.execute(
                    select(Achievement.slug)
                    .join(UserAchievement, UserAchievement.achievement_id == Achievement.id)
                    .where(UserAchievement.user_id == user_id)
                )
            )
            .scalars()
            .all()
        )
        return {str(slug) for slug in rows}


@pytest.mark.asyncio
async def test_rating_unlocks_tier_and_reports_it(async_client: AsyncClient) -> None:
    user_id = await _login(async_client, telegram_user_id=950001)
    await _seed_achievement(
        slug='rated-count-1',
        family_slug='rated-count',
        tier=1,
        target_value=1,
        progress_metric='rated_count',
    )
    film = await _create_film(kinopoisk_id=9500011)

    session_factory = get_session_factory()
    async with session_factory() as session:
        await ensure_default_category(session, user_id)
        service = CreateUserCardService(session)
        await service.execute(
            user_id,
            _card_payload(film_id=film.id, kinopoisk_id=film.kinopoisk_id),
        )
        unlocked = service.newly_unlocked_achievements

    assert [item.slug for item in unlocked] == ['rated-count-1']
    assert 'rated-count-1' in await _unlocked_slugs(user_id)


@pytest.mark.asyncio
async def test_unlock_is_idempotent(async_client: AsyncClient) -> None:
    user_id = await _login(async_client, telegram_user_id=950002)
    await _seed_achievement(
        slug='rated-count-1',
        family_slug='rated-count',
        tier=1,
        target_value=1,
        progress_metric='rated_count',
    )
    film = await _create_film(kinopoisk_id=9500021)
    await _rate_film(user_id, film)

    session_factory = get_session_factory()
    async with session_factory() as session:
        again = await EvaluateAchievementsService.build(session).execute(user_id)
    assert again == []


@pytest.mark.asyncio
async def test_locked_achievement_exposes_progress(async_client: AsyncClient) -> None:
    user_id = await _login(async_client, telegram_user_id=950003)
    await _seed_achievement(
        slug='rated-count-5',
        family_slug='rated-count',
        tier=1,
        target_value=5,
        progress_metric='rated_count',
    )
    film = await _create_film(kinopoisk_id=9500031)
    await _rate_film(user_id, film)

    session_factory = get_session_factory()
    async with session_factory() as session:
        items = await ListUserAchievementsService.build(session).execute(user_id)

    item = next(i for i in items if i.slug == 'rated-count-5')
    assert item.unlocked is False
    assert item.progress_current == 1
    assert item.progress_target == 5
    assert item.progress_percent == 20.0


@pytest.mark.asyncio
async def test_share_achievement_creates_feed_post_once(async_client: AsyncClient) -> None:
    user_id = await _login(async_client, telegram_user_id=950004)
    await _seed_achievement(
        slug='rated-count-1',
        family_slug='rated-count',
        tier=1,
        target_value=1,
        progress_metric='rated_count',
    )
    film = await _create_film(kinopoisk_id=9500041)
    await _rate_film(user_id, film)

    session_factory = get_session_factory()
    async with session_factory() as session:
        post = await ShareAchievementService.build(session).execute(
            user_id=user_id,
            achievement_slug='rated-count-1',
        )
        assert post.achievement_id is not None

        with pytest.raises(ShareAchievementService.AlreadyShared):
            await ShareAchievementService.build(session).execute(
                user_id=user_id,
                achievement_slug='rated-count-1',
            )

        count = (
            (await session.execute(select(FeedPost.id).where(FeedPost.user_id == user_id)))
            .scalars()
            .all()
        )
        assert len(count) == 1


@pytest.mark.asyncio
async def test_share_locked_achievement_rejected(async_client: AsyncClient) -> None:
    user_id = await _login(async_client, telegram_user_id=950005)
    await _seed_achievement(
        slug='rated-count-50',
        family_slug='rated-count',
        tier=1,
        target_value=50,
        progress_metric='rated_count',
    )

    session_factory = get_session_factory()
    async with session_factory() as session:
        with pytest.raises(ShareAchievementService.AchievementNotUnlocked):
            await ShareAchievementService.build(session).execute(
                user_id=user_id,
                achievement_slug='rated-count-50',
            )


@pytest.mark.asyncio
async def test_compare_endpoint_returns_diff(async_client: AsyncClient) -> None:
    viewer_id = await _login(async_client, telegram_user_id=950006)
    # A second login on the same client replaces the session cookie, so the target user is
    # created directly and the viewer stays authenticated.
    session_factory = get_session_factory()
    async with session_factory() as session:
        target = User(telegram_user_id=950007, profile_slug='achv2-target-950007')
        session.add(target)
        await session.commit()
        await session.refresh(target)
        target_id = target.id
    await _seed_achievement(
        slug='rated-count-1',
        family_slug='rated-count',
        tier=1,
        target_value=1,
        progress_metric='rated_count',
    )
    film = await _create_film(kinopoisk_id=9500061)
    await _rate_film(viewer_id, film)

    response = await async_client.get(f'/api/users/{target_id}/achievements/compare')
    assert response.status_code == 200
    payload = response.json()
    assert [item['slug'] for item in payload['only_viewer']] == ['rated-count-1']
    assert payload['only_target'] == []
    assert payload['shared'] == []


@pytest.mark.asyncio
async def test_compare_requires_target_user(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=950008)
    response = await async_client.get(
        '/api/users/00000000-0000-0000-0000-000000000000/achievements/compare'
    )
    assert response.status_code == 404


def test_rarity_tier_buckets() -> None:
    assert rarity_tier_for_percent(None) is None
    assert rarity_tier_for_percent(50.0) == 'common'
    assert rarity_tier_for_percent(10.0) == 'uncommon'
    assert rarity_tier_for_percent(2.0) == 'rare'
    assert rarity_tier_for_percent(0.5) == 'epic'
    assert rarity_tier_for_percent(0.05) == 'legendary'


@pytest.mark.asyncio
async def test_my_achievements_endpoint_returns_catalog(async_client: AsyncClient) -> None:
    await _login(async_client, telegram_user_id=950009)
    await _seed_achievement(
        slug='rated-count-10',
        family_slug='rated-count',
        tier=1,
        target_value=10,
        progress_metric='rated_count',
    )

    response = await async_client.get('/api/me/achievements')
    assert response.status_code == 200
    items = response.json()['items']
    item = next(i for i in items if i['slug'] == 'rated-count-10')
    assert item['kind'] == 'milestone'
    assert item['family_slug'] == 'rated-count'
    assert item['progress_target'] == 10
    assert item['unlocked'] is False
