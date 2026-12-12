package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SocialInsights returns community size; taste peers deferred to later port.
func SocialInsights(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ProfileSocialInsights, error) {
	var mutual int
	err := pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM "user" WHERE id <> $1`, userID).Scan(&mutual)
	if err != nil {
		return ProfileSocialInsights{}, err
	}
	peers, err := TastePeers(ctx, pool, userID)
	if err != nil {
		return ProfileSocialInsights{}, err
	}
	return ProfileSocialInsights{
		MutualSubscriptionsCount: mutual,
		TastePeers:               peers,
	}, nil
}
