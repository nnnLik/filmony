package profile

import (
	"context"

	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AppBootstrap matches AppBootstrapResponse.
type AppBootstrap struct {
	Profile    MyProfile       `json:"profile"`
	FeedForYou cards.FeedPage `json:"feed_for_you"`
}

// BuildAppBootstrap loads profile + first personal feed page.
func BuildAppBootstrap(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, feedLimit int) (AppBootstrap, error) {
	if feedLimit < 1 {
		feedLimit = 20
	}
	if feedLimit > 50 {
		feedLimit = 50
	}
	prof, err := GetMyProfile(ctx, pool, userID)
	if err != nil {
		return AppBootstrap{}, err
	}
	feed, err := cards.ListPersonalFeed(ctx, pool, userID, nil, feedLimit, cards.FeedModeDefault)
	if err != nil {
		return AppBootstrap{}, err
	}
	return AppBootstrap{Profile: prof, FeedForYou: feed}, nil
}