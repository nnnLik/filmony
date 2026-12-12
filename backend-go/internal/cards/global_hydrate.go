package cards

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HydrateGlobalCards builds global feed card items with feed_source global.
func HydrateGlobalCards(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, ids []int) ([]FeedPageItem, error) {
	return hydrateFeedCards(ctx, pool, viewer, ids, "global")
}

// HydrateGlobalPosts builds global feed post items.
func HydrateGlobalPosts(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, ids []int) ([]FeedPageItem, error) {
	return hydrateFeedPosts(ctx, pool, viewer, ids, "global")
}
