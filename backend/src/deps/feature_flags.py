from __future__ import annotations

from typing import Annotated

from fastapi import Depends, HTTPException, Request
from sqlalchemy.ext.asyncio import AsyncSession

from const.feature_flags import FeatureFlag
from core.database import get_db
from deps.auth import OptionalUser
from services.developer.set_developer_mode import log_developer_feature_access
from services.feature_flags.resolve_feature_flags import ResolveFeatureFlagsService


def require_feature(flag: FeatureFlag):
    """Server-side gate for a feature flag.

    Disabled features return ``404`` so their existence is not revealed. A
    developer with developer mode enabled passes via the bypass in
    ``ResolveFeatureFlagsService``.
    """

    async def _dependency(
        request: Request,
        user: OptionalUser,
        db: Annotated[AsyncSession, Depends(get_db)],
    ) -> None:
        flags = await ResolveFeatureFlagsService.build(db).execute(user)
        if flags[flag]:
            return
        raise HTTPException(status_code=404, detail='not found')

    return _dependency


def log_feature_bypass(
    *,
    user,
    flag: FeatureFlag,
    path: str,
) -> None:
    """Emit an audit event when a developer reaches a feature through the bypass."""
    if user is None:
        return
    log_developer_feature_access(
        user_id=user.id,
        telegram_user_id=user.telegram_user_id,
        feature=flag.value,
        path=path,
    )
