from __future__ import annotations

from dataclasses import dataclass
from enum import StrEnum
from uuid import UUID

from sqlalchemy import Select, select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User


class SubscriptionListType(StrEnum):
    followers = 'followers'
    following = 'following'
    both = 'both'


class SubscriptionRelationType(StrEnum):
    follower = 'follower'
    following = 'following'


@dataclass(frozen=True, slots=True)
class SubscriptionListItem:
    id: UUID
    profile_slug: str
    username: str | None
    first_name: str | None
    last_name: str | None
    photo_url: str | None
    display_name: str | None
    relation_type: SubscriptionRelationType


class TargetUserNotFoundError(Exception):
    pass


class ListUserSubscriptionsService:
    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def execute(
        self, target_user_id: UUID, _relation_filter: SubscriptionListType
    ) -> list[SubscriptionListItem]:
        target = await self._session.execute(select(User.id).where(User.id == target_user_id))
        if target.scalar_one_or_none() is None:
            raise TargetUserNotFoundError

        return await self._fetch_items(
            select(User).where(User.id != target_user_id).order_by(User.profile_slug.asc()),
            SubscriptionRelationType.following,
        )

    async def _fetch_items(
        self, statement: Select[tuple[User]], relation_type: SubscriptionRelationType
    ) -> list[SubscriptionListItem]:
        result = await self._session.execute(statement)
        users = result.scalars().all()
        return [
            SubscriptionListItem(
                id=user.id,
                profile_slug=user.profile_slug,
                username=user.username,
                first_name=user.first_name,
                last_name=user.last_name,
                photo_url=user.photo_url,
                display_name=user.display_name,
                relation_type=relation_type,
            )
            for user in users
        ]
