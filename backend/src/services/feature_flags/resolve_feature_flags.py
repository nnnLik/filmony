from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy.ext.asyncio import AsyncSession

from conf import settings
from const.feature_flags import DEVELOPER_BYPASS_FLAGS, FeatureFlag
from models.user import User
from services.developer.get_developer_mode import GetDeveloperModeService
from services.developer.is_developer import IsDeveloperService


@dataclass
class ResolveFeatureFlagsService:
    """Resolves feature flags for a user, applying the developer bypass.

    Global values come from settings. A developer with developer mode enabled
    gets every flag in ``DEVELOPER_BYPASS_FLAGS`` forced to ``True``.
    """

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user: User | None) -> dict[FeatureFlag, bool]:
        flags = self._global_flags()
        if user is None:
            return flags
        if not IsDeveloperService.build().execute(user):
            return flags
        if not await GetDeveloperModeService.build(self._session).execute(user.id):
            return flags
        for flag in DEVELOPER_BYPASS_FLAGS:
            flags[flag] = True
        return flags

    @staticmethod
    def _global_flags() -> dict[FeatureFlag, bool]:
        ff = settings.feature_flags
        return {
            FeatureFlag.YEAR_RECAP_ENABLED: ff.year_recap_enabled,
            FeatureFlag.YEAR_RECAP_PUBLIC_ENABLED: ff.year_recap_public_enabled,
            FeatureFlag.YEAR_RECAP_MUSIC_ENABLED: ff.year_recap_music_enabled,
            FeatureFlag.YEAR_RECAP_DETAILS_ENABLED: ff.year_recap_details_enabled,
            FeatureFlag.YEAR_RECAP_SHARE_ENABLED: ff.year_recap_share_enabled,
            FeatureFlag.YEAR_RECAP_TELEGRAM_ENABLED: ff.year_recap_telegram_enabled,
        }
