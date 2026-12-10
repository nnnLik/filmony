from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException
from fastapi.responses import Response
from sqlalchemy.ext.asyncio import AsyncSession

from api.achievements.schemas import (
    AchievementComparisonResponse,
    MyAchievementsListResponse,
    SetAchievementPinsRequest,
    ShareAchievementResponse,
    build_achievement_comparison_response,
    build_my_achievements_list_response,
)
from core.database import get_db
from deps.auth import CurrentUser
from services.achievements.compare_user_achievements import CompareUserAchievementsService
from services.achievements.list_user_achievements import ListUserAchievementsService
from services.achievements.set_user_achievement_pins import SetUserAchievementPinsService
from services.achievements.share_achievement import ShareAchievementService
from services.profile.get_public_user_by_id import GetPublicUserByIdService

router = APIRouter(tags=['achievements'])


@router.get('/me/achievements', response_model=MyAchievementsListResponse)
async def list_my_achievements(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> MyAchievementsListResponse:
    items = await ListUserAchievementsService.build(db).execute(user.id)
    return build_my_achievements_list_response(items)


@router.put('/me/achievement-pins', status_code=204)
async def set_my_achievement_pins(
    body: SetAchievementPinsRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> Response:
    service = SetUserAchievementPinsService.build(db)
    try:
        await service.execute(user.id, body.achievement_slugs)
    except SetUserAchievementPinsService.TooManyPins:
        raise HTTPException(status_code=400, detail='max 3 achievement pins allowed') from None
    except SetUserAchievementPinsService.DuplicateSlug:
        raise HTTPException(status_code=400, detail='duplicate achievement slug') from None
    except SetUserAchievementPinsService.AchievementNotFound:
        raise HTTPException(status_code=404, detail='achievement not found') from None
    except SetUserAchievementPinsService.AchievementNotUnlocked:
        raise HTTPException(status_code=400, detail='achievement not unlocked') from None
    return Response(status_code=204)


@router.post(
    '/me/achievements/{slug}/share',
    response_model=ShareAchievementResponse,
    summary='Поделиться полученной ачивкой в ленте',
)
async def share_my_achievement(
    slug: str,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> ShareAchievementResponse:
    service = ShareAchievementService.build(db)
    try:
        post = await service.execute(user_id=user.id, achievement_slug=slug)
    except ShareAchievementService.AchievementNotFound:
        raise HTTPException(status_code=404, detail='achievement not found') from None
    except ShareAchievementService.AchievementNotUnlocked:
        raise HTTPException(status_code=400, detail='achievement not unlocked') from None
    except ShareAchievementService.AlreadyShared:
        raise HTTPException(
            status_code=409,
            detail='achievement already shared in the last 24 hours',
        ) from None
    return ShareAchievementResponse(feed_post_id=int(post.id))


@router.get(
    '/users/{user_id}/achievements/compare',
    response_model=AchievementComparisonResponse,
    summary='Сравнить ачивки с другим пользователем',
)
async def compare_user_achievements(
    user_id: UUID,
    viewer: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> AchievementComparisonResponse:
    target = await GetPublicUserByIdService(db).execute(user_id)
    if target is None:
        raise HTTPException(status_code=404, detail='user not found')
    comparison = await CompareUserAchievementsService.build(db).execute(
        viewer_user_id=viewer.id,
        target_user_id=user_id,
    )
    return build_achievement_comparison_response(comparison)
