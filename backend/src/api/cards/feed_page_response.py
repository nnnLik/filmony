from __future__ import annotations

from sqlalchemy.ext.asyncio import AsyncSession

from api.cards.feed_post_feed_mapping import feed_post_feed_item_to_response
from api.cards.schemas import (
    FeedPostFeedItemResponse,
    UserCardFeedItemResponse,
    UserCardFeedPageResponse,
)
from api.cards.user_card_feed_mapping import user_card_feed_item_to_response
from api.films.award_badges import film_award_badge_responses_by_film_ids
from api.films.schemas import FilmAwardBadgeResponse
from services.cards.list_user_card_feed import (
    FeedPostFeedItem,
    UserCardFeedItem,
    UserCardFeedPage,
)


async def build_user_card_feed_page_response(
    db: AsyncSession,
    page: UserCardFeedPage,
    *,
    feed_head_version: int = 0,
) -> UserCardFeedPageResponse:
    film_ids = [
        item.film_id
        for item in page.items
        if not isinstance(item, FeedPostFeedItem) and item.film_id is not None
    ]
    award_badges_by_film_id = await film_award_badge_responses_by_film_ids(db, film_ids)
    out_items: list[UserCardFeedItemResponse | FeedPostFeedItemResponse] = []
    for item in page.items:
        if isinstance(item, FeedPostFeedItem):
            out_items.append(feed_post_feed_item_to_response(item))
            continue
        badges: list[FilmAwardBadgeResponse] = []
        if item.film_id is not None:
            badges = award_badges_by_film_id.get(item.film_id, [])
        out_items.append(user_card_feed_item_to_response(item, award_badges=badges))
    return UserCardFeedPageResponse(
        items=out_items,
        next_cursor=page.next_cursor,
        feed_head_version=feed_head_version,
    )
