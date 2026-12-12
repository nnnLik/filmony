"""Filter candidate user ids to those that exist in the ``user`` table.

Friends-only mode treats every member as a mutual friend for batch visibility.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User


@dataclass
class FilterMutualPartnerIdsService:
    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, *, viewer_user_id: UUID, candidate_ids: list[UUID]) -> set[UUID]:
        del viewer_user_id
        unique = set(candidate_ids)
        if not unique:
            return set()

        existing = set(
            (await self._session.execute(select(User.id).where(User.id.in_(unique)))).scalars(),
        )
        return existing & unique
