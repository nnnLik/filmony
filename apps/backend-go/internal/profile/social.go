package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// SocialInsights returns community size; taste peers deferred to later port.
func SocialInsights(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ProfileSocialInsights, error) {
	mutual, err := db.New(pool).CountUsersExcept(ctx, pgconv.UUID(userID))
	if err != nil {
		return ProfileSocialInsights{}, err
	}
	peers, err := TastePeers(ctx, pool, userID)
	if err != nil {
		return ProfileSocialInsights{}, err
	}
	return ProfileSocialInsights{
		MutualSubscriptionsCount: int(mutual),
		TastePeers:               peers,
	}, nil
}
