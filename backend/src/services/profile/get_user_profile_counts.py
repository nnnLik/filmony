from __future__ import annotations

from dataclasses import dataclass
from uuid import UUID

from sqlalchemy import func, select
from sqlalchemy.ext.asyncio import AsyncSession

from models.user import User
from models.user_card import UserCard
from models.watchlist_entry import WatchlistEntry


@dataclass(frozen=True, slots=True)
class UserProfileCounts:
    movie_cards: int
    watchlist_films: int
    favorites: int
    friends: int
    followers_count: int
    following_count: int


class GetUserProfileCountsService:
    """Aggregate counts for profile headers.

    ``movie_cards`` counts rated UserCard rows only (excludes planned / later).
    """

    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def execute(self, user_id: UUID) -> UserProfileCounts:
        movie_cards = (
            select(func.count(UserCard.id))
            .where(UserCard.user_id == user_id, UserCard.is_planned.is_(False))
            .scalar_subquery()
        )
        favorites = (
            select(func.count(UserCard.id))
            .where(UserCard.user_id == user_id, UserCard.is_favorite.is_(True))
            .scalar_subquery()
        )
        watchlist_films = (
            select(func.count(WatchlistEntry.id))
            .where(WatchlistEntry.user_id == user_id)
            .scalar_subquery()
        )
        members_total = select(func.count(User.id)).scalar_subquery()
        row = (
            await self._session.execute(
                select(movie_cards, watchlist_films, favorites, members_total),
            )
        ).one()
        total_members = int(row[3])
        friends = max(total_members - 1, 0)
        return UserProfileCounts(
            movie_cards=int(row[0]),
            watchlist_films=int(row[1]),
            favorites=int(row[2]),
            friends=friends,
            followers_count=0,
            following_count=0,
        )
