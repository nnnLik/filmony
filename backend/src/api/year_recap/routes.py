from __future__ import annotations

import asyncio
import datetime as dt
from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException, Path
from fastapi.responses import Response
from sqlalchemy.ext.asyncio import AsyncSession

from api.year_recap.schemas import (
    YearRecapBannerListResponse,
    YearRecapBannerResponse,
    YearRecapResponse,
    YearRecapVisibilityRequest,
    YearRecapVisibilityResponse,
)
from conf import settings
from const.feature_flags import FeatureFlag
from const.year_recap_film_music import (
    YEAR_RECAP_MUSIC_CACHE_CONTROL,
    film_music_by_kinopoisk_id,
)
from core.database import get_db
from core.rustfs_s3_client import (
    RustfsClientError,
    RustfsKeyNotFoundError,
    get_rustfs_object_bytes,
)
from deps.auth import CurrentUser, OptionalUser
from deps.feature_flags import require_feature
from models.year_recap_snapshot import YearRecapSnapshot
from services.developer.get_developer_mode import GetDeveloperModeService
from services.developer.is_developer import IsDeveloperService
from services.feature_flags.resolve_feature_flags import ResolveFeatureFlagsService
from services.profile.get_public_user_by_id import GetPublicUserByIdService
from services.year_recap.build_year_recap import BuildYearRecapService
from services.year_recap.get_or_build_year_recap import (
    GetOrBuildYearRecapService,
    GetYearRecapSnapshotService,
    SetYearRecapVisibilityService,
)

router = APIRouter(prefix='/me/year-recap', tags=['year-recap'])
public_router = APIRouter(prefix='/users', tags=['year-recap'])
music_router = APIRouter(prefix='/year-recap', tags=['year-recap'])

YearPath = Annotated[int, Path(ge=2000, le=2100)]


def _snapshot_response(snapshot: YearRecapSnapshot) -> YearRecapResponse:
    return YearRecapResponse(
        year=snapshot.year,
        is_final=snapshot.is_final,
        is_hidden=snapshot.is_hidden,
        payload=snapshot.payload,
    )


def _banner_from_payload(year: int, payload: dict, is_final: bool) -> YearRecapBannerResponse:
    archetype = payload.get('archetype') or {}
    top = (payload.get('top') or {}).get('top_films_year') or []
    first = top[0] if top else None
    return YearRecapBannerResponse(
        year=year,
        archetype_title=str(archetype.get('title') or ''),
        top_film_title=first.get('title') if first else None,
        top_film_rating=first.get('rating') if first else None,
        is_final=is_final,
    )


@router.get(
    '/banners',
    response_model=YearRecapBannerListResponse,
    dependencies=[Depends(require_feature(FeatureFlag.YEAR_RECAP_ENABLED))],
    summary='Year recap banners for profile surfaces',
)
async def get_my_year_recap_banners(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapBannerListResponse:
    recap_reader = GetYearRecapSnapshotService.build(db)
    builder = BuildYearRecapService.build(db)
    snapshot = await recap_reader.latest(user.id)
    if snapshot is not None and not await builder.is_eligible(user.id, year=snapshot.year):
        snapshot = None
    if snapshot is None:
        # First visit: build the snapshot so the banner can appear immediately.
        try:
            snapshot = await GetOrBuildYearRecapService.build(db).execute(
                user.id,
                year=dt.datetime.now(dt.UTC).year,
            )
        except BuildYearRecapService.RecapNotFound:
            return YearRecapBannerListResponse(items=[])
    return YearRecapBannerListResponse(
        items=[_banner_from_payload(snapshot.year, snapshot.payload, snapshot.is_final)],
    )


@router.get(
    '/latest',
    response_model=YearRecapResponse,
    dependencies=[Depends(require_feature(FeatureFlag.YEAR_RECAP_ENABLED))],
    summary='My latest year recap',
)
async def get_my_latest_year_recap(
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapResponse:
    builder = BuildYearRecapService.build(db)
    snapshot = await GetYearRecapSnapshotService.build(db).latest(user.id)
    if snapshot is None or not await builder.is_eligible(user.id, year=snapshot.year):
        raise HTTPException(status_code=404, detail='year recap not found')
    return _snapshot_response(snapshot)


@router.get(
    '/{year}',
    response_model=YearRecapResponse,
    dependencies=[Depends(require_feature(FeatureFlag.YEAR_RECAP_ENABLED))],
    summary='My year recap for a given year',
)
async def get_my_year_recap(
    year: YearPath,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapResponse:
    try:
        snapshot = await GetOrBuildYearRecapService.build(db).execute(user.id, year=year)
    except BuildYearRecapService.RecapNotFound:
        raise HTTPException(status_code=404, detail='year recap not found') from None
    return _snapshot_response(snapshot)


@router.patch(
    '/{year}/visibility',
    response_model=YearRecapVisibilityResponse,
    dependencies=[Depends(require_feature(FeatureFlag.YEAR_RECAP_ENABLED))],
    summary='Show or hide my year recap from other users',
)
async def patch_my_year_recap_visibility(
    year: YearPath,
    body: YearRecapVisibilityRequest,
    user: CurrentUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapVisibilityResponse:
    try:
        snapshot = await SetYearRecapVisibilityService.build(db).execute(
            user.id,
            year=year,
            hidden=body.hidden,
        )
    except SetYearRecapVisibilityService.SnapshotNotFound:
        raise HTTPException(status_code=404, detail='year recap not found') from None
    return YearRecapVisibilityResponse(year=snapshot.year, is_hidden=snapshot.is_hidden)


async def _viewer_can_read_public_recap(
    db: AsyncSession,
    viewer,
) -> bool:
    """Public recap is visible when the flag is on, or to a developer in dev mode."""
    flags = await ResolveFeatureFlagsService.build(db).execute(viewer)
    return flags[FeatureFlag.YEAR_RECAP_PUBLIC_ENABLED]


async def _viewer_developer_preview(db: AsyncSession, viewer) -> bool:
    """Developer with server-side dev mode can preview hidden recaps."""
    if viewer is None:
        return False
    if not IsDeveloperService.build().execute(viewer):
        return False
    return await GetDeveloperModeService.build(db).execute(viewer.id)


def _reject_hidden_snapshot(snapshot: YearRecapSnapshot, *, allow_hidden: bool) -> None:
    if snapshot.is_hidden and not allow_hidden:
        raise HTTPException(status_code=404, detail='year recap not found')


@public_router.get(
    '/{user_id}/year-recap/latest',
    response_model=YearRecapResponse,
    summary='Latest public year recap of a user',
)
async def get_user_latest_year_recap(
    user_id: UUID,
    viewer: OptionalUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapResponse:
    if not await _viewer_can_read_public_recap(db, viewer):
        raise HTTPException(status_code=404, detail='not found')
    allow_hidden = await _viewer_developer_preview(db, viewer)
    target = await GetPublicUserByIdService(db).execute(user_id)
    if target is None:
        raise HTTPException(status_code=404, detail='user not found')
    snapshot_service = GetYearRecapSnapshotService.build(db)
    snapshot = (
        await snapshot_service.latest(target.id)
        if allow_hidden
        else await snapshot_service.latest_visible(target.id)
    )
    builder = BuildYearRecapService.build(db)
    if snapshot is not None and not await builder.is_eligible(target.id, year=snapshot.year):
        snapshot = None
    if snapshot is None:
        # First visit: build the current year so a developer can review any user.
        try:
            snapshot = await GetOrBuildYearRecapService.build(db).execute(
                target.id,
                year=dt.datetime.now(dt.UTC).year,
            )
        except BuildYearRecapService.RecapNotFound:
            raise HTTPException(status_code=404, detail='year recap not found') from None
    _reject_hidden_snapshot(snapshot, allow_hidden=allow_hidden)
    return _snapshot_response(snapshot)


@public_router.get(
    '/{user_id}/year-recap/{year}',
    response_model=YearRecapResponse,
    summary='Public year recap of a user',
)
async def get_user_year_recap(
    user_id: UUID,
    year: YearPath,
    viewer: OptionalUser,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> YearRecapResponse:
    if not await _viewer_can_read_public_recap(db, viewer):
        raise HTTPException(status_code=404, detail='not found')
    allow_hidden = await _viewer_developer_preview(db, viewer)
    target = await GetPublicUserByIdService(db).execute(user_id)
    if target is None:
        raise HTTPException(status_code=404, detail='user not found')
    snapshot = await GetYearRecapSnapshotService.build(db).execute(target.id, year=year)
    if snapshot is None:
        # First visit: build the snapshot so a developer can review any user.
        try:
            snapshot = await GetOrBuildYearRecapService.build(db).execute(target.id, year=year)
        except BuildYearRecapService.RecapNotFound:
            raise HTTPException(status_code=404, detail='year recap not found') from None
    _reject_hidden_snapshot(snapshot, allow_hidden=allow_hidden)
    return _snapshot_response(snapshot)


@music_router.get('/music/{kinopoisk_id}.mp3', summary='Year recap film loop from RustFS')
async def get_year_recap_music(kinopoisk_id: int) -> Response:
    entry = film_music_by_kinopoisk_id().get(kinopoisk_id)
    if entry is None:
        raise HTTPException(status_code=404, detail='not found') from None
    internal = settings.reaction_media.rustfs_internal_base_url.strip().rstrip('/')
    if not internal:
        raise HTTPException(status_code=503, detail='music storage not configured') from None
    bucket = settings.reaction_media.rustfs_bucket.strip()
    access = settings.reaction_media.rustfs_access_key.strip()
    secret = settings.reaction_media.rustfs_secret_key.strip()
    if not bucket or not access or not secret:
        raise HTTPException(status_code=503, detail='music storage not configured') from None
    try:
        result = await asyncio.to_thread(
            get_rustfs_object_bytes,
            endpoint_url=internal,
            access_key_id=access,
            secret_access_key=secret,
            bucket=bucket,
            key=entry.asset_key,
        )
    except RustfsKeyNotFoundError:
        raise HTTPException(status_code=404, detail='not found') from None
    except RustfsClientError:
        raise HTTPException(status_code=502, detail='storage unreachable') from None
    return Response(
        content=result.body,
        media_type='audio/mpeg',
        headers={'Cache-Control': YEAR_RECAP_MUSIC_CACHE_CONTROL},
    )
