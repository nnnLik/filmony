from __future__ import annotations

import datetime as dt
from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, File, HTTPException, Query, UploadFile
from fastapi.responses import Response
from sqlalchemy.ext.asyncio import AsyncSession

from api.cards.feed_page_response import build_user_card_feed_page_response
from api.profile.schemas import (
    AppBootstrapResponse,
    EveningForTwoPickResponse,
    MonthlyRecapResponse,
    MyProfileResponse,
    MyUserCardCategoryCreateRequest,
    MyUserCardCategoryListResponse,
    MyUserCardCategoryRenameRequest,
    MyUserCardCategoryResponse,
    MyUserCardTagStatItem,
    MyUserCardTagStatsResponse,
    PersonalDigestResponse,
    PlannedUserCardResponse,
    ProfileUpdateRequest,
    UserCardsExportCsvResponse,
    WatchlistEntryItemResponse,
    WatchlistEntryUpdateRequest,
    WatchlistFilmCreateRequest,
    WatchlistMembershipResponse,
    WatchlistOverlapListResponse,
    build_evening_for_two_pick_response,
    build_monthly_recap_response,
    build_my_profile_response,
    build_personal_digest_response,
    build_watchlist_entry_item_response,
    build_watchlist_overlap_list_response,
)
from conf import settings
from core.database import get_db
from deps.auth import CurrentUser
from models.catalog_item import CatalogProvider
from models.film import Film
from services.cards.get_planned_user_card import GetPlannedUserCardService
from services.personal_digest.build_personal_digest import BuildPersonalDigestService
from services.profile.build_app_bootstrap import BuildAppBootstrapService
from services.profile.build_monthly_recap import (
    BuildMonthlyRecapService,
    previous_complete_month,
)
from services.profile.clear_my_avatar import ClearMyAvatarService
from services.profile.export_my_user_cards_csv_telegram import ExportMyUserCardsCsvTelegramService
from services.profile.get_user_profile_counts import GetUserProfileCountsService
from services.profile.list_my_user_card_tag_stats import ListMyUserCardTagStatsService
from services.profile.set_my_avatar import SetMyAvatarService
from services.profile.update_my_profile import UpdateMyProfileService
from services.telegram.send_bot_message import SendTelegramBotMessageService
from services.user_card_categories.create_user_card_category import (
    CreateUserCardCategoryService,
)
from services.user_card_categories.list_my_user_card_categories import (
    ListMyUserCardCategoriesService,
)
from services.user_card_categories.rename_user_card_category import (
    RenameUserCardCategoryService,
)
from services.watchlist.create_watchlist_entry import CreateWatchlistEntryService
from services.watchlist.create_watchlist_entry_from_catalog import (
    CreateWatchlistEntryFromCatalogService,
)
from services.watchlist.create_watchlist_entry_from_film import (
    CreateWatchlistEntryFromFilmService,
)
from services.watchlist.delete_watchlist_entry import DeleteWatchlistEntryService
from services.watchlist.get_my_watchlist_presence import GetMyWatchlistPresenceService
from services.watchlist.list_user_watchlist_entries import ListUserWatchlistEntriesService
from services.watchlist.list_watchlist_overlaps import ListWatchlistOverlapsService
from services.watchlist.pick_evening_for_two_film import PickEveningForTwoFilmService
from services.watchlist.update_watchlist_entry import UpdateWatchlistEntryService
from services.watchlist.watchlist_card_id import watchlist_card_id_for_provider
from utils.avatar_photo_url import AVATAR_MAX_BYTES

router = APIRouter(prefix='/me', tags=['profile'])


async def _hydrated_entry_response(
    db: AsyncSession,
    user_id: UUID,
    entry_id: int,
) -> WatchlistEntryItemResponse:
    item = await ListUserWatchlistEntriesService(db).execute_for_entry(user_id, entry_id)
    if item is None:
        raise HTTPException(status_code=500, detail='watchlist entry missing after create')
    return build_watchlist_entry_item_response(item)


@router.get(
    '/card-categories',
    response_model=MyUserCardCategoryListResponse,
    summary='Мои категории/полки для карточек',
)
async def list_my_card_categories(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyUserCardCategoryListResponse:
    rows = await ListMyUserCardCategoriesService.build(db).execute(user.id)
    return MyUserCardCategoryListResponse(
        items=[
            MyUserCardCategoryResponse(id=r.id, name=r.name, created_at=r.created_at) for r in rows
        ]
    )


@router.post(
    '/card-categories',
    response_model=MyUserCardCategoryResponse,
    summary='Создать категорию карточек',
)
async def create_my_card_category(
    body: MyUserCardCategoryCreateRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyUserCardCategoryResponse:
    try:
        row = await CreateUserCardCategoryService.build(db).execute(user.id, body.name)
    except CreateUserCardCategoryService.CategoryValidationError as e:
        raise HTTPException(status_code=422, detail=str(e)) from e
    except CreateUserCardCategoryService.DuplicateCategoryNameError:
        raise HTTPException(status_code=409, detail='category already exists') from None
    return MyUserCardCategoryResponse(id=row.id, name=row.name, created_at=row.created_at)


@router.patch(
    '/card-categories/{category_id}',
    response_model=MyUserCardCategoryResponse,
    summary='Переименовать категорию карточек',
)
async def rename_my_card_category(
    category_id: int,
    body: MyUserCardCategoryRenameRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyUserCardCategoryResponse:
    try:
        row = await RenameUserCardCategoryService.build(db).execute(user.id, category_id, body.name)
    except RenameUserCardCategoryService.CategoryNotFoundError:
        raise HTTPException(status_code=404, detail='category not found') from None
    except RenameUserCardCategoryService.CategoryValidationError as e:
        raise HTTPException(status_code=422, detail=str(e)) from e
    except RenameUserCardCategoryService.DuplicateCategoryNameError:
        raise HTTPException(status_code=409, detail='category name already exists') from None
    return MyUserCardCategoryResponse(id=row.id, name=row.name, created_at=row.created_at)


@router.get(
    '/movie-card-tags',
    response_model=MyUserCardTagStatsResponse,
    summary='Теги с карточек текущего пользователя (частота) для автодополнения',
)
async def get_my_movie_card_tags(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    limit: int = Query(default=400, ge=1, le=500),
) -> MyUserCardTagStatsResponse:
    rows = await ListMyUserCardTagStatsService(db).execute(user.id, limit=limit)
    return MyUserCardTagStatsResponse(
        items=[MyUserCardTagStatItem(tag=r.tag, use_count=r.use_count) for r in rows]
    )


@router.get(
    '/bootstrap',
    response_model=AppBootstrapResponse,
    summary='Cold-start: профиль и первая страница ленты «Для вас»',
)
async def get_app_bootstrap(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    feed_limit: int = Query(default=20, ge=1, le=50),
) -> AppBootstrapResponse:
    dto = await BuildAppBootstrapService.build(db).execute(user, feed_limit=feed_limit)
    profile = build_my_profile_response(dto.user, dto.counts)
    feed_for_you = await build_user_card_feed_page_response(db, dto.feed_for_you)
    return AppBootstrapResponse(profile=profile, feed_for_you=feed_for_you)


@router.get(
    '/profile',
    response_model=MyProfileResponse,
    summary='Текущий пользователь: полный профиль для редактирования',
)
async def get_my_profile(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyProfileResponse:
    counts = await GetUserProfileCountsService(db).execute(user.id)
    return build_my_profile_response(user, counts)


@router.patch(
    '/profile',
    response_model=MyProfileResponse,
    summary='Обновить поля своего профиля',
)
async def patch_my_profile(
    body: ProfileUpdateRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyProfileResponse:
    patch = body.model_dump(exclude_unset=True)
    if not patch:
        counts = await GetUserProfileCountsService(db).execute(user.id)
        return build_my_profile_response(user, counts)

    try:
        updated = await UpdateMyProfileService(db).execute(user.id, patch)
    except ValueError as e:
        raise HTTPException(status_code=422, detail=str(e)) from e

    counts = await GetUserProfileCountsService(db).execute(updated.id)
    return build_my_profile_response(updated, counts)


async def _read_avatar_upload(file: UploadFile, max_bytes: int) -> bytes:
    chunks: list[bytes] = []
    total = 0
    while True:
        chunk = await file.read(64 * 1024)
        if not chunk:
            break
        total += len(chunk)
        if total > max_bytes:
            raise HTTPException(status_code=413, detail='file too large') from None
        chunks.append(chunk)
    return b''.join(chunks)


@router.post(
    '/avatar',
    response_model=MyProfileResponse,
    summary='Поставить свою аватарку',
)
async def post_my_avatar(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    file: UploadFile = File(...),
) -> MyProfileResponse:
    content_type = (file.content_type or '').strip()
    try:
        data = await _read_avatar_upload(file, AVATAR_MAX_BYTES)
        updated = await SetMyAvatarService.build(db).execute(user.id, content_type, data)
    except HTTPException:
        raise
    except SetMyAvatarService.AvatarValidationError as exc:
        raise HTTPException(status_code=400, detail=str(exc)) from exc
    except SetMyAvatarService.AvatarStorageError as exc:
        msg = str(exc).lower()
        status = 503 if 'not configured' in msg else 502
        raise HTTPException(status_code=status, detail=str(exc)) from exc
    except SetMyAvatarService.UserNotFound:
        raise HTTPException(status_code=404, detail='user not found') from None
    counts = await GetUserProfileCountsService(db).execute(updated.id)
    return build_my_profile_response(updated, counts)


@router.delete(
    '/avatar',
    response_model=MyProfileResponse,
    summary='Убрать свою аватарку и вернуть фото из Telegram',
)
async def delete_my_avatar(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyProfileResponse:
    try:
        updated = await ClearMyAvatarService.build(db).execute(user.id)
    except ClearMyAvatarService.AvatarStorageError as exc:
        msg = str(exc).lower()
        status = 503 if 'not configured' in msg else 502
        raise HTTPException(status_code=status, detail=str(exc)) from exc
    except ClearMyAvatarService.UserNotFound:
        raise HTTPException(status_code=404, detail='user not found') from None
    counts = await GetUserProfileCountsService(db).execute(updated.id)
    return build_my_profile_response(updated, counts)


@router.post(
    '/watchlist',
    response_model=WatchlistEntryItemResponse,
    status_code=201,
    summary='Добавить тему в список «Позже»',
)
async def post_my_watchlist_entry(
    body: WatchlistFilmCreateRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> WatchlistEntryItemResponse:
    created_at = dt.datetime.now(dt.UTC)
    watch_tag = body.watch_tag.value
    watchlist_opts = {
        'company': body.company,
        'category_id': body.category_id,
        'watch_note': body.watch_note,
        'watch_with_user_id': body.watch_with_user_id,
        'watch_with_user_ids': body.watch_with_user_ids,
    }
    try:
        if body.film_id is not None:
            result = await CreateWatchlistEntryFromFilmService.build(db).execute(
                actor_user_id=user.id,
                film_id=body.film_id,
                watch_tag=watch_tag,
                created_at=created_at,
                **watchlist_opts,
            )
            entry_id = int(result.entry.actor_entry.id)
        elif body.catalog_item_id is not None:
            result = await CreateWatchlistEntryFromCatalogService.build(db).execute(
                actor_user_id=user.id,
                catalog_item_id=body.catalog_item_id,
                watch_tag=watch_tag,
                created_at=created_at,
                **watchlist_opts,
            )
            entry_id = int(result.entry.actor_entry.id)
        elif body.card_id is not None and body.provider_meta is not None:
            result = await CreateWatchlistEntryService.build(db).execute(
                actor_user_id=user.id,
                card_id=body.card_id,
                provider_meta=body.provider_meta,
                watch_tag=watch_tag,
                created_at=created_at,
                **watchlist_opts,
            )
            entry_id = int(result.actor_entry.id)
        else:
            raise HTTPException(
                status_code=422,
                detail='provide film_id, catalog_item_id, or card_id with provider_meta',
            )
    except CreateWatchlistEntryFromFilmService.FilmNotFoundError:
        raise HTTPException(status_code=404, detail='film not found') from None
    except CreateWatchlistEntryFromCatalogService.CatalogItemNotFoundError:
        raise HTTPException(status_code=404, detail='catalog item not found') from None
    except (
        CreateWatchlistEntryFromFilmService.MovieAlreadyRatedForFilmError,
        CreateWatchlistEntryFromCatalogService.MovieAlreadyRatedForCatalogError,
    ):
        raise HTTPException(
            status_code=422,
            detail='movie card already exists for this film',
        ) from None
    except CreateWatchlistEntryService.WatchlistEntryAlreadyExistsError:
        raise HTTPException(status_code=409, detail='watchlist entry already exists') from None
    except CreateWatchlistEntryService.WatchWithUserNotFoundError:
        raise HTTPException(status_code=404, detail='watch with user not found') from None
    except CreateWatchlistEntryService.NotMutualWatchPartnerError:
        raise HTTPException(
            status_code=422, detail='watch with user is not a mutual friend'
        ) from None

    return await _hydrated_entry_response(db, user.id, entry_id)


@router.patch(
    '/watchlist/{entry_id}',
    response_model=WatchlistEntryItemResponse,
    summary='Обновить метаданные записи «Позже»',
)
async def patch_my_watchlist_entry(
    entry_id: int,
    body: WatchlistEntryUpdateRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> WatchlistEntryItemResponse:
    try:
        result = await UpdateWatchlistEntryService.build(db).execute(
            actor_user_id=user.id,
            entry_id=entry_id,
            company=body.company,
            category_id=body.category_id,
            watch_note=body.watch_note,
            watch_with_user_id=body.watch_with_user_id,
            watch_with_user_ids=body.watch_with_user_ids,
        )
    except UpdateWatchlistEntryService.WatchlistEntryNotFoundError:
        raise HTTPException(status_code=404, detail='watchlist entry not found') from None
    except UpdateWatchlistEntryService.WatchWithUserNotFoundError:
        raise HTTPException(status_code=404, detail='watch with user not found') from None
    except UpdateWatchlistEntryService.NotMutualWatchPartnerError:
        raise HTTPException(
            status_code=422, detail='watch with user is not a mutual friend'
        ) from None
    except ValueError as e:
        raise HTTPException(status_code=422, detail=str(e)) from e

    return await _hydrated_entry_response(db, user.id, int(result.actor_entry.id))


@router.get(
    '/planned-card',
    response_model=PlannedUserCardResponse,
    summary='Planned card metadata for prefill when rating from «Позже»',
)
async def get_my_planned_card(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    card_id: str | None = Query(default=None, min_length=1, max_length=128),
    film_id: int | None = Query(default=None, ge=1),
    catalog_item_id: int | None = Query(default=None, ge=1),
) -> PlannedUserCardResponse:
    if card_id is None and film_id is None and catalog_item_id is None:
        raise HTTPException(
            status_code=422,
            detail='provide card_id, film_id, or catalog_item_id',
        )
    planned = await GetPlannedUserCardService.build(db).execute(
        user.id,
        card_id=card_id,
        film_id=film_id,
        catalog_item_id=catalog_item_id,
    )
    if planned is None:
        raise HTTPException(status_code=404, detail='planned card not found')
    return PlannedUserCardResponse(
        user_card_id=planned.user_card_id,
        company=planned.company,
        category_id=planned.category_id,
        watch_note=planned.watch_note,
    )


@router.get(
    '/watchlist/overlaps',
    response_model=WatchlistOverlapListResponse,
    summary='Совпадения «Позже» с взаимными подписками',
)
async def get_my_watchlist_overlaps(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    limit: int = Query(default=20, ge=1, le=50),
) -> WatchlistOverlapListResponse:
    page = await ListWatchlistOverlapsService.build(db).execute(user.id, limit=limit)
    return build_watchlist_overlap_list_response(page)


@router.get(
    '/watchlist/evening-for-two',
    response_model=EveningForTwoPickResponse,
    summary='Подбор фильма на вечер для двоих из общего «Позже»',
)
async def get_evening_for_two_pick(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    partner_user_id: UUID = Query(...),
) -> EveningForTwoPickResponse:
    try:
        pick = await PickEveningForTwoFilmService.build(db).execute(
            actor_user_id=user.id,
            partner_user_id=partner_user_id,
        )
    except PickEveningForTwoFilmService.PartnerNotMutual:
        raise HTTPException(status_code=403, detail='not_mutual') from None
    except PickEveningForTwoFilmService.NoEveningPick:
        raise HTTPException(status_code=404, detail='no_evening_pick') from None
    return build_evening_for_two_pick_response(pick)


@router.get(
    '/watchlist/presence',
    response_model=WatchlistMembershipResponse,
    summary='Проверить наличие темы в моём списке «Позже» по card_id',
)
async def get_my_watchlist_presence(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
    card_id: str = Query(..., min_length=1, max_length=128),
) -> WatchlistMembershipResponse:
    present = await GetMyWatchlistPresenceService.build(db).execute(user.id, card_id)
    return WatchlistMembershipResponse(in_watchlist=present)


@router.get(
    '/watchlist/films/{film_id}',
    response_model=WatchlistMembershipResponse,
    summary='Проверить, есть ли фильм в моём списке «Позже»',
)
async def get_my_watchlist_film_presence(
    film_id: int,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> WatchlistMembershipResponse:
    film = await db.get(Film, film_id)
    if film is None:
        return WatchlistMembershipResponse(in_watchlist=False)
    card_id = watchlist_card_id_for_provider(CatalogProvider.kinopoisk, str(film.kinopoisk_id))
    present = await GetMyWatchlistPresenceService.build(db).execute(user.id, card_id)
    return WatchlistMembershipResponse(in_watchlist=present)


@router.delete(
    '/watchlist/{entry_id}',
    status_code=204,
    response_class=Response,
    summary='Удалить запись из списка «Позже» по entry_id',
)
async def delete_my_watchlist_entry(
    entry_id: int,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    try:
        await DeleteWatchlistEntryService.build(db).execute_by_entry_id(user.id, entry_id)
    except DeleteWatchlistEntryService.WatchlistEntryNotFoundError:
        raise HTTPException(status_code=404, detail='watchlist entry not found') from None
    return Response(status_code=204)


@router.delete(
    '/watchlist/films/{film_id}',
    status_code=204,
    response_class=Response,
    summary='Убрать фильм из списка «Позже»',
)
async def delete_my_watchlist_film(
    film_id: int,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    try:
        await DeleteWatchlistEntryService.build(db).execute_by_film_id(user.id, film_id)
    except DeleteWatchlistEntryService.WatchlistEntryNotFoundError:
        raise HTTPException(status_code=404, detail='watchlist entry not found') from None
    return Response(status_code=204)


@router.get(
    '/recap/latest',
    response_model=MonthlyRecapResponse,
    summary='Monthly recap for the latest complete calendar month',
)
async def get_my_latest_monthly_recap(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MonthlyRecapResponse:
    year, month = previous_complete_month()
    try:
        recap = await BuildMonthlyRecapService.build(db).execute(
            user.id,
            year=year,
            month=month,
        )
    except BuildMonthlyRecapService.InvalidMonth:
        raise HTTPException(status_code=422, detail='invalid month') from None
    except BuildMonthlyRecapService.RecapNotFound:
        raise HTTPException(status_code=404, detail='recap not found') from None
    return build_monthly_recap_response(recap)


@router.get(
    '/recap/{year}/{month}',
    response_model=MonthlyRecapResponse,
    summary='Monthly recap for a specific calendar month (UTC)',
)
async def get_my_monthly_recap(
    year: int,
    month: int,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MonthlyRecapResponse:
    if year < 2000 or year > 2100:
        raise HTTPException(status_code=422, detail='invalid year')
    try:
        recap = await BuildMonthlyRecapService.build(db).execute(
            user.id,
            year=year,
            month=month,
        )
    except BuildMonthlyRecapService.InvalidMonth:
        raise HTTPException(status_code=422, detail='invalid month') from None
    except BuildMonthlyRecapService.RecapNotFound:
        raise HTTPException(status_code=404, detail='recap not found') from None
    return build_monthly_recap_response(recap)


@router.get(
    '/digest/week/latest',
    response_model=PersonalDigestResponse,
    summary='Weekly digest for the latest complete ISO week',
)
async def get_my_latest_weekly_digest(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> PersonalDigestResponse:
    try:
        digest = await BuildPersonalDigestService.build(db).execute(user.id, period='week')
    except BuildPersonalDigestService.DigestNotFound:
        raise HTTPException(status_code=404, detail='digest not found') from None
    return build_personal_digest_response(digest)


@router.get(
    '/digest/week/{period_key}',
    response_model=PersonalDigestResponse,
    summary='Weekly digest for a specific ISO week (e.g. 2026-W19)',
)
async def get_my_weekly_digest(
    period_key: str,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> PersonalDigestResponse:
    try:
        digest = await BuildPersonalDigestService.build(db).execute(
            user.id,
            period='week',
            period_key=period_key,
        )
    except ValueError:
        raise HTTPException(status_code=422, detail='invalid period key') from None
    except BuildPersonalDigestService.DigestNotFound:
        raise HTTPException(status_code=404, detail='digest not found') from None
    return build_personal_digest_response(digest)


@router.get(
    '/digest/month/latest',
    response_model=MonthlyRecapResponse,
    summary='Monthly digest for the latest complete calendar month',
)
async def get_my_latest_monthly_digest(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MonthlyRecapResponse:
    year, month = previous_complete_month()
    try:
        recap = await BuildMonthlyRecapService.build(db).execute(
            user.id,
            year=year,
            month=month,
        )
    except BuildMonthlyRecapService.InvalidMonth:
        raise HTTPException(status_code=422, detail='invalid month') from None
    except BuildMonthlyRecapService.RecapNotFound:
        raise HTTPException(status_code=404, detail='recap not found') from None
    return build_monthly_recap_response(recap)


@router.get(
    '/digest/month/{year}/{month}',
    response_model=MonthlyRecapResponse,
    summary='Monthly digest for a specific calendar month (UTC)',
)
async def get_my_monthly_digest(
    year: int,
    month: int,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MonthlyRecapResponse:
    if year < 2000 or year > 2100:
        raise HTTPException(status_code=422, detail='invalid year')
    try:
        recap = await BuildMonthlyRecapService.build(db).execute(
            user.id,
            year=year,
            month=month,
        )
    except BuildMonthlyRecapService.InvalidMonth:
        raise HTTPException(status_code=422, detail='invalid month') from None
    except BuildMonthlyRecapService.RecapNotFound:
        raise HTTPException(status_code=404, detail='recap not found') from None
    return build_monthly_recap_response(recap)


@router.post(
    '/cards/export-csv',
    response_model=UserCardsExportCsvResponse,
    summary='Отправить CSV со всеми своими карточками в Telegram',
)
async def post_export_my_movie_cards_csv(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> UserCardsExportCsvResponse:
    svc = ExportMyUserCardsCsvTelegramService.build(db)
    try:
        await svc.execute(user)
    except SendTelegramBotMessageService.TelegramChatUnavailable:
        raise HTTPException(
            status_code=422,
            detail={
                'code': 'telegram_chat_unavailable',
                'message': (
                    'Чтобы получать уведомления, откройте бота в Telegram '
                    'и нажмите «Start» / «Запустить», затем попробуйте снова.'
                ),
                'bot_username': settings.telegram.bot_username,
            },
        ) from None
    except SendTelegramBotMessageService.TelegramDeliveryFailed as e:
        raise HTTPException(
            status_code=502,
            detail={
                'code': 'telegram_delivery_failed',
                'message': 'Не удалось связаться с Telegram. Попробуйте позже.',
            },
        ) from e

    return UserCardsExportCsvResponse(status='sent')
