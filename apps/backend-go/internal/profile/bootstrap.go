package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AppBootstrap matches AppBootstrapResponse.
type AppBootstrap struct {
	Profile MyProfile `json:"profile"`
}

// BuildAppBootstrap loads the authenticated user's profile for app startup.
func BuildAppBootstrap(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, feedLimit int) (AppBootstrap, error) {
	_ = feedLimit
	prof, err := GetMyProfile(ctx, pool, userID)
	if err != nil {
		return AppBootstrap{}, err
	}
	return AppBootstrap{Profile: prof}, nil
}
