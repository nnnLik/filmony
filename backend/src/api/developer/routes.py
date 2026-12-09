from __future__ import annotations

from typing import Annotated

from fastapi import APIRouter, Depends
from sqlalchemy.ext.asyncio import AsyncSession

from api.developer.schemas import (
    DeveloperModeResponse,
    DeveloperModeUpdateRequest,
    FeatureFlagsResponse,
)
from core.database import get_db
from deps.auth import CurrentUser
from deps.developer import RequireDeveloper
from services.developer.get_developer_mode import GetDeveloperModeService
from services.developer.is_developer import IsDeveloperService
from services.developer.set_developer_mode import SetDeveloperModeService
from services.feature_flags.resolve_feature_flags import ResolveFeatureFlagsService

router = APIRouter(prefix='/me', tags=['developer'])


@router.get(
    '/developer-mode',
    response_model=DeveloperModeResponse,
    summary='Developer mode state for the current user',
)
async def get_my_developer_mode(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> DeveloperModeResponse:
    is_developer = IsDeveloperService.build().execute(user)
    if not is_developer:
        return DeveloperModeResponse(is_developer=False, enabled=False)
    enabled = await GetDeveloperModeService.build(db).execute(user.id)
    return DeveloperModeResponse(is_developer=True, enabled=enabled)


@router.patch(
    '/developer-mode',
    response_model=DeveloperModeResponse,
    summary='Toggle developer mode (developer only)',
)
async def patch_my_developer_mode(
    body: DeveloperModeUpdateRequest,
    user: RequireDeveloper,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> DeveloperModeResponse:
    enabled = await SetDeveloperModeService.build(db).execute(user, enabled=body.enabled)
    return DeveloperModeResponse(is_developer=True, enabled=enabled)


@router.get(
    '/feature-flags',
    response_model=FeatureFlagsResponse,
    summary='Resolved feature flags for the current user',
)
async def get_my_feature_flags(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> FeatureFlagsResponse:
    flags = await ResolveFeatureFlagsService.build(db).execute(user)
    developer_mode = IsDeveloperService.build().execute(
        user
    ) and await GetDeveloperModeService.build(db).execute(user.id)
    return FeatureFlagsResponse(
        flags={flag.value: value for flag, value in flags.items()},
        developer_mode=developer_mode,
    )
