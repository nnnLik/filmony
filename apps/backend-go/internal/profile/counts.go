package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ProfileCounts matches UserProfileCounts.
type ProfileCounts struct {
	MovieCards     int
	WatchlistFilms int
	Favorites      int
	Friends        int
	FollowersCount int
	FollowingCount int
}

// LoadProfileCounts loads aggregate counts for profile headers.
func LoadProfileCounts(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ProfileCounts, error) {
	row, err := db.New(pool).GetProfileCountsByUserID(ctx, pgconv.UUID(userID))
	if err != nil {
		return ProfileCounts{}, err
	}
	friends := int(row.Column4) - 1
	if friends < 0 {
		friends = 0
	}
	return ProfileCounts{
		MovieCards:     int(row.Column1),
		WatchlistFilms: int(row.Column2),
		Favorites:      int(row.Column3),
		Friends:        friends,
	}, nil
}
