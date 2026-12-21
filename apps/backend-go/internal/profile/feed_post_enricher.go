package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FeedPostEnricher batch-hydrates feed post API items (set from feedposts at init).
type FeedPostEnricher func(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []FeedPostItem) error

var feedPostEnricher FeedPostEnricher

// SetFeedPostEnricher registers the feedposts enrichment implementation.
func SetFeedPostEnricher(fn FeedPostEnricher) {
	feedPostEnricher = fn
}

func enrichFeedPostItems(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []FeedPostItem) error {
	if feedPostEnricher == nil || len(items) == 0 {
		return nil
	}
	return feedPostEnricher(ctx, pool, viewerID, items)
}
