"""Persist and read year recap snapshots."""

from __future__ import annotations

import dataclasses
import datetime as dt
import json
from dataclasses import dataclass
from typing import Any, Self
from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from models.year_recap_snapshot import YearRecapSnapshot
from services.year_recap.build_year_recap import PAYLOAD_VERSION, BuildYearRecapService
from services.year_recap.dto import YearRecapPayload


def payload_to_dict(payload: YearRecapPayload) -> dict[str, Any]:
    return json.loads(json.dumps(dataclasses.asdict(payload), default=str))


@dataclass
class GetOrBuildYearRecapService:
    """Returns a stored snapshot, rebuilding it when missing or outdated."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(
        self,
        user_id: UUID,
        *,
        year: int,
        now: dt.datetime | None = None,
    ) -> YearRecapSnapshot:
        now = now or dt.datetime.now(dt.UTC)
        existing = (
            await self._session.execute(
                select(YearRecapSnapshot).where(
                    YearRecapSnapshot.user_id == user_id,
                    YearRecapSnapshot.year == year,
                )
            )
        ).scalar_one_or_none()

        builder = BuildYearRecapService.build(self._session)
        if existing is not None and (
            existing.payload_version == PAYLOAD_VERSION or existing.is_final
        ):
            if not await builder.is_eligible(user_id, year=year):
                await self._session.delete(existing)
                await self._session.commit()
                raise BuildYearRecapService.RecapNotFound
            return existing

        payload = await builder.execute(
            user_id,
            year=year,
            now=now,
        )
        data = payload_to_dict(payload)

        if existing is None:
            existing = YearRecapSnapshot(
                user_id=user_id,
                year=year,
                payload=data,
                payload_version=PAYLOAD_VERSION,
                computed_at=now,
                is_final=payload.is_final,
                library_listed_at=now,
            )
            self._session.add(existing)
        else:
            existing.payload = data
            existing.payload_version = PAYLOAD_VERSION
            existing.computed_at = now
            existing.is_final = payload.is_final
            if existing.library_listed_at is None:
                existing.library_listed_at = existing.computed_at or now

        await self._session.commit()
        await self._session.refresh(existing)
        return existing


@dataclass
class GetYearRecapSnapshotService:
    """Reads a stored snapshot without rebuilding."""

    _session: AsyncSession

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID, *, year: int) -> YearRecapSnapshot | None:
        return (
            await self._session.execute(
                select(YearRecapSnapshot).where(
                    YearRecapSnapshot.user_id == user_id,
                    YearRecapSnapshot.year == year,
                )
            )
        ).scalar_one_or_none()

    async def latest(self, user_id: UUID) -> YearRecapSnapshot | None:
        return (
            await self._session.execute(
                select(YearRecapSnapshot)
                .where(YearRecapSnapshot.user_id == user_id)
                .order_by(YearRecapSnapshot.year.desc())
                .limit(1)
            )
        ).scalar_one_or_none()

    async def latest_visible(self, user_id: UUID) -> YearRecapSnapshot | None:
        return (
            await self._session.execute(
                select(YearRecapSnapshot)
                .where(
                    YearRecapSnapshot.user_id == user_id,
                    YearRecapSnapshot.is_hidden.is_(False),
                )
                .order_by(YearRecapSnapshot.year.desc())
                .limit(1)
            )
        ).scalar_one_or_none()


@dataclass
class SetYearRecapVisibilityService:
    """Toggles whether a recap is visible to other users."""

    _session: AsyncSession

    class SnapshotNotFound(Exception):
        pass

    @classmethod
    def build(cls, session: AsyncSession) -> Self:
        return cls(_session=session)

    async def execute(self, user_id: UUID, *, year: int, hidden: bool) -> YearRecapSnapshot:
        snapshot = await GetYearRecapSnapshotService.build(self._session).execute(
            user_id,
            year=year,
        )
        if snapshot is None:
            raise self.SnapshotNotFound
        snapshot.is_hidden = hidden
        await self._session.commit()
        await self._session.refresh(snapshot)
        return snapshot
