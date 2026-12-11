from __future__ import annotations

import datetime as dt
from typing import Annotated, Literal
from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException, Query
from fastapi.responses import Response
from sqlalchemy.ext.asyncio import AsyncSession

from api.cards.feed_post_feed_mapping import feed_post_feed_item_to_response
from api.cards.schemas import UserFeedPostsPageResponse
from api.profile.schemas import (
    MyUserCardCategoryListResponse,
    MyUserCardCategoryResponse,
    MyUserCardTagStatItem,
    MyUserCardTagStatsResponse,
    PublicProfileResponse,
    SubscriptionListResponse,
    UserActivityHeatmapResponse,
    UserCardPageResponse,
    UserCardStatsApiResponse,
    WatchlistEntryPageResponse,
    build_public_profile_response,
    build_subscription_list_response,
    build_user_activity_heatmap_response,
    build_user_card_page_response,
    build_user_card_stats_response,
    build_watchlist_entry_page_response,
)
from core.database import get_db
from deps.auth import CurrentUser
from models.card_enums import CardCompany, CardMoodAfter, CardMoodBefore
from models.user import User
from services.achievements.get_rarest_achievement import GetRarestAchievementService
from services.achievements.list_pinned_achievements import ListPinnedAchievementsService
from services.catalog.card_community_fields import load_card_community_fields
from services.profile.get_avatar_media import GetAvatarMediaService
from services.profile.get_public_user_by_id import GetPublicUserByIdService
from services.profile.get_telegram_avatar_bytes import GetTelegramAvatarBytesService
from services.profile.get_user_activity_heatmap import GetUserActivityHeatmapService
from services.profile.get_user_card_stats import GetUserCardStatsService
from services.profile.get_user_profile_counts import GetUserProfileCountsService
from services.profile.get_user_profile_social_insights import GetUserProfileSocialInsightsService
from services.profile.list_my_user_card_tag_stats import ListMyUserCardTagStatsService
from services.profile.list_user_cards import ListUserCardsService
from services.profile.list_user_feed_posts import ListUserFeedPostsService
from services.subscriptions.create_user_subscription import (
    CreateUserSubscriptionService,
    SelfSubscriptionError,
    UserAlreadySubscribedError,
)
from services.subscriptions.create_user_subscription import (
    TargetUserNotFoundError as SubscriptionTargetUserNotFoundCreateError,
)
from services.subscriptions.delete_user_subscription import (
    DeleteUserSubscriptionService,
    SubscriptionNotFoundError,
)
from services.subscriptions.delete_user_subscription import (
    TargetUserNotFoundError as SubscriptionTargetUserNotFoundDeleteError,
)
from services.subscriptions.list_user_subscriptions import (
    ListUserSubscriptionsService,
    SubscriptionListType,
)
from services.subscriptions.list_user_subscriptions import (
    TargetUserNotFoundError as SubscriptionTargetUserNotFoundListError,
)
from services.user_card_categories.list_public_user_card_categories import (
    ListPublicUserCardCategoriesService,
)
from services.watchlist.list_user_watchlist_entries import ListUserWatchlistEntriesService

router = APIRouter(prefix='/users', tags=['users'])

ProfileCardsSort = Literal['recent', 'rating_desc', 'rating_asc']


def _normalize_filter_tags(raw: list[str] | None) -> list[str]:
    if not raw:
        return []
    out: list[str] = []
    seen: set[str] = set()
    for item in raw:
        s = item.strip()
        if s == '' or len(s) > 80:
            continue
        key = s.lower()
        if key in seen:
            continue
        seen.add(key)
        out.append(s)
        if len(out) >= 8:
            break
    return out


_PRIVACY_DOC = (
    'Публичный профиль доступен любому пользователю с валидной сессией. '
    'Несуществующий пользователь отдаётся как 404 (без утечки факта существования slug/id в смежных сценариях).'
)


def _not_found() -> HTTPException:
    return HTTPException(status_code=404, detail='user not found')


async def _public_profile_or_404(
    target: User | None,
    db: AsyncSession,
) -> PublicProfileResponse:
    if target is None:
        raise _not_found()
    counts = await GetUserProfileCountsService(db).execute(target.id)
    pinned = await ListPinnedAchievementsService.build(db).execute(target.id)
    rarest = await GetRarestAchievementService.build(db).execute(target.id)
    return build_public_profile_response(
        target,
        counts,
        pinned_achievements=pinned,
        rarest_achievement=rarest,
    )


@router.get(
    '/avatar-media/{media_key:path}',
    summary='Своя аватарка из RustFS',
)
async def get_user_avatar_media(media_key: str) -> Response:
    try:
        result = await GetAvatarMediaService.build().execute(media_key)
    except GetAvatarMediaService.NotFound:
        raise HTTPException(status_code=404, detail='not found') from None
    except GetAvatarMediaService.NotConfigured:
        raise HTTPException(status_code=503, detail='media proxy not configured') from None
    except GetAvatarMediaService.Unreachable:
        raise HTTPException(status_code=502, detail='storage unreachable') from None
    media = result.content_type or 'application/octet-stream'
    return Response(
        content=result.body,
        media_type=media,
        headers={'Cache-Control': 'public, max-age=86400'},
    )


@router.get(
    '/{user_id}/telegram-avatar',
    summary='Текущее фото профиля Telegram без токена бота в ссылке',
)
async def get_user_telegram_avatar(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    try:
        photo = await GetTelegramAvatarBytesService.build(db).execute(user_id)
    except GetTelegramAvatarBytesService.NotFound:
        raise HTTPException(status_code=404, detail='not found') from None
    return Response(
        content=photo.body,
        media_type=photo.content_type,
        headers={
            'Cache-Control': 'public, max-age=300',
            'X-Content-Type-Options': 'nosniff',
        },
    )


@router.get(
    '/{user_id}',
    response_model=PublicProfileResponse,
    summary='Публичный профиль по внутреннему id',
    description=_PRIVACY_DOC,
)
async def get_user_by_id(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> PublicProfileResponse:
    user = await GetPublicUserByIdService(db).execute(user_id)
    return await _public_profile_or_404(user, db)


@router.get(
    '/{user_id}/movie-card-tags',
    response_model=MyUserCardTagStatsResponse,
    summary='Кастомные теги с карточек пользователя (частота) — для фильтра в профиле',
)
async def list_user_movie_card_tags(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    limit: int = Query(default=200, ge=1, le=500),
) -> MyUserCardTagStatsResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    cap = min(limit, 500)
    rows = await ListMyUserCardTagStatsService(db).execute(user_id, limit=cap)
    return MyUserCardTagStatsResponse(
        items=[MyUserCardTagStatItem(tag=r.tag, use_count=r.use_count) for r in rows]
    )


@router.get(
    '/{user_id}/card-categories',
    response_model=MyUserCardCategoryListResponse,
    summary='Полки/категории карточек пользователя (для фильтра в публичном профиле)',
    description=(
        _PRIVACY_DOC
        + ' Возвращает только существующие полки пользователя без создания полки по умолчанию.'
    ),
)
async def list_public_user_card_categories(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyUserCardCategoryListResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    rows = await ListPublicUserCardCategoriesService.build(db).execute(user_id)
    return MyUserCardCategoryListResponse(
        items=[
            MyUserCardCategoryResponse(id=r.id, name=r.name, created_at=r.created_at) for r in rows
        ]
    )


@router.get(
    '/{user_id}/cards',
    response_model=UserCardPageResponse,
    summary='Карточки фильмов пользователя (пагинация)',
)
async def list_user_cards(
    user_id: UUID,
    viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    cursor: str | None = None,
    limit: int = Query(default=20, ge=1),
    favorites_only: bool = Query(
        default=False,
        description='Только избранные: при sort=recent — по времени отметки; при rating_* — по оценке',
    ),
    sort: ProfileCardsSort = Query(
        default='recent',
        description='recent — новые первыми; rating_desc — выше оценка; rating_asc — ниже оценка',
    ),
    tag: list[str] | None = Query(
        default=None,
        description='Кастомный тег карточки; повтор параметра — пересечение (AND)',
    ),
    year_min: int | None = Query(default=None, ge=1874, le=2100),
    year_max: int | None = Query(default=None, ge=1874, le=2100),
    company: CardCompany | None = Query(default=None, description='С кем смотрел'),
    mood_before: CardMoodBefore | None = Query(default=None, description='Настроение до'),
    mood_after: CardMoodAfter | None = Query(default=None, description='Итог просмотра'),
    category_id: int | None = Query(
        default=None,
        ge=1,
        description='Фильтр по полке/категории карточек пользователя (id категории этого пользователя)',
    ),
    film_title: str | None = Query(
        default=None,
        max_length=120,
        description='Подстрока в названии фильма (только карточки этого пользователя, без внешних API)',
    ),
    completed_on: dt.date | None = Query(
        default=None,
        description='Только карточки, завершённые в указанный день (UTC, YYYY-MM-DD)',
    ),
    director_kinopoisk_id: int | None = Query(
        default=None,
        ge=1,
        description='Фильтр по Kinopoisk ID режиссёра (primary_director_kinopoisk_id фильма)',
    ),
    actor_kinopoisk_id: int | None = Query(
        default=None,
        ge=1,
        description='Фильтр по Kinopoisk ID актёра (film_actor.person)',
    ),
    franchise_key: str | None = Query(
        default=None,
        max_length=64,
        description='Фильтр по ключу франшизы фильма',
    ),
    genre: str | None = Query(
        default=None,
        max_length=64,
        description='Фильтр по slug жанра (Film.genres)',
    ),
    year_recaps_only: bool = Query(
        default=False,
        description='Только карточки итогов года в библиотеке',
    ),
) -> UserCardPageResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    if year_min is not None and year_max is not None and year_min > year_max:
        raise HTTPException(status_code=422, detail='year_min must be <= year_max')
    cap = min(limit, 50)
    tags_norm = _normalize_filter_tags(tag)
    company_val = company.value if company is not None else None
    mood_before_val = mood_before.value if mood_before is not None else None
    mood_after_val = mood_after.value if mood_after is not None else None
    try:
        page = await ListUserCardsService(db).execute(
            user_id,
            cursor,
            cap,
            favorites_only=favorites_only,
            sort=sort,
            tags_all=tags_norm,
            year_min=year_min,
            year_max=year_max,
            company=company_val,
            mood_before=mood_before_val,
            mood_after=mood_after_val,
            film_title_search=film_title,
            category_id=category_id,
            completed_on=completed_on,
            director_kinopoisk_id=director_kinopoisk_id,
            actor_kinopoisk_id=actor_kinopoisk_id,
            franchise_key=franchise_key,
            genre=genre,
            year_recaps_only=year_recaps_only,
            viewer_user_id=viewer.id,
        )
    except ListUserCardsService.InvalidCursor:
        raise HTTPException(status_code=422, detail='invalid cursor') from None
    except ListUserCardsService.InvalidCategoryFilter:
        raise HTTPException(status_code=422, detail='invalid category for user') from None
    except ListUserCardsService.InvalidGenreFilter:
        raise HTTPException(status_code=422, detail='invalid genre') from None
    film_items = [item for item in page.items if item.year_recap_year is None]
    community = await load_card_community_fields(
        db,
        cards=film_items,
        viewer_user_id=viewer.id,
        owner_user_id=user_id,
    )
    community_by_card_id = {
        card_id: (fields.community_avg_rating, fields.is_contrarian)
        for card_id, fields in community.items()
    }
    return build_user_card_page_response(page, community_by_card_id=community_by_card_id)


@router.get(
    '/{user_id}/watchlist',
    response_model=WatchlistEntryPageResponse,
    summary='Список «Позже» пользователя (все провайдеры)',
)
async def list_user_watchlist(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    cursor: str | None = None,
    limit: int = Query(default=20, ge=1, le=50),
) -> WatchlistEntryPageResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    cap = min(limit, 50)
    try:
        page = await ListUserWatchlistEntriesService(db).execute(user_id, cursor, cap)
    except ListUserWatchlistEntriesService.InvalidCursor:
        raise HTTPException(status_code=422, detail='invalid cursor') from None
    return build_watchlist_entry_page_response(page)


@router.get(
    '/{user_id}/feed-posts',
    response_model=UserFeedPostsPageResponse,
    summary='Текстовые посты пользователя (вкладка «Посты» в профиле)',
)
async def list_user_feed_posts(
    user_id: UUID,
    viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    cursor: str | None = None,
    limit: int = Query(default=20, ge=1, le=50),
) -> UserFeedPostsPageResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    cap = min(limit, 50)
    try:
        page = await ListUserFeedPostsService(db).execute(user_id, cursor, cap, viewer.id)
    except ListUserFeedPostsService.InvalidCursor:
        raise HTTPException(status_code=422, detail='invalid cursor') from None
    return UserFeedPostsPageResponse(
        items=[feed_post_feed_item_to_response(it) for it in page.items],
        next_cursor=page.next_cursor,
    )


@router.get(
    '/{user_id}/activity-heatmap',
    response_model=UserActivityHeatmapResponse,
    summary='Активность карточек (heatmap) и распределение по полкам',
)
async def get_user_activity_heatmap(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    activity_category_id: int | None = Query(
        default=None,
        ge=1,
        description='Фильтр активности heatmap по полке (id категории этого пользователя)',
    ),
) -> UserActivityHeatmapResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    try:
        heatmap = await GetUserActivityHeatmapService.build(db).execute(
            user_id,
            activity_category_id=activity_category_id,
        )
    except GetUserActivityHeatmapService.InvalidCategoryFilter:
        raise HTTPException(status_code=422, detail='invalid category for user') from None
    return build_user_activity_heatmap_response(
        activity_distribution=heatmap.activity_distribution,
        activity_start=heatmap.activity_start,
        activity_end=heatmap.activity_end,
        category_distribution=heatmap.category_distribution,
    )


@router.get(
    '/{user_id}/stats',
    response_model=UserCardStatsApiResponse,
    summary='Агрегированная статистика карточек фильмов пользователя',
)
async def get_user_movie_card_stats(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    activity_category_id: int | None = Query(
        default=None,
        ge=1,
        description='Фильтр активности heatmap по полке (id категории этого пользователя)',
    ),
) -> UserCardStatsApiResponse:
    exists = await GetPublicUserByIdService(db).execute(user_id)
    if exists is None:
        raise _not_found()
    try:
        stats = await GetUserCardStatsService.build(db).execute(
            user_id,
            activity_category_id=activity_category_id,
        )
    except GetUserCardStatsService.InvalidCategoryFilter:
        raise HTTPException(status_code=422, detail='invalid category for user') from None
    social = await GetUserProfileSocialInsightsService.build(db).execute(user_id)
    return build_user_card_stats_response(stats, social=social)


@router.post(
    '/{user_id}/subscriptions',
    status_code=204,
    response_class=Response,
    summary='Подписаться на пользователя',
)
async def create_subscription(
    user_id: UUID,
    viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    try:
        await CreateUserSubscriptionService(db).execute(viewer.id, user_id)
    except SelfSubscriptionError:
        raise HTTPException(status_code=422, detail='cannot subscribe to self') from None
    except SubscriptionTargetUserNotFoundCreateError:
        raise _not_found() from None
    except UserAlreadySubscribedError:
        raise HTTPException(status_code=409, detail='subscription already exists') from None
    return Response(status_code=204)


@router.delete(
    '/{user_id}/subscriptions',
    status_code=204,
    response_class=Response,
    summary='Отписаться от пользователя',
)
async def delete_subscription(
    user_id: UUID,
    viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    try:
        await DeleteUserSubscriptionService(db).execute(viewer.id, user_id)
    except SubscriptionTargetUserNotFoundDeleteError:
        raise _not_found() from None
    except SubscriptionNotFoundError:
        raise HTTPException(status_code=404, detail='subscription not found') from None
    return Response(status_code=204)


@router.get(
    '/{user_id}/subscriptions',
    response_model=SubscriptionListResponse,
    summary='Список подписчиков/подписок пользователя',
)
async def list_subscriptions(
    user_id: UUID,
    _viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    relation: SubscriptionListType = Query(default=SubscriptionListType.both, alias='type'),
) -> SubscriptionListResponse:
    try:
        items = await ListUserSubscriptionsService(db).execute(user_id, relation)
    except SubscriptionTargetUserNotFoundListError:
        raise _not_found() from None
    return build_subscription_list_response(items)
