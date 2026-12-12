package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProfileCounts matches UserProfileCounts.
type ProfileCounts struct {
	MovieCards      int
	WatchlistFilms  int
	Favorites       int
	Friends         int
	FollowersCount  int
	FollowingCount  int
}

// LoadProfileCounts loads aggregate counts for profile headers.
func LoadProfileCounts(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ProfileCounts, error) {
	const q = `
SELECT
  (SELECT COUNT(*)::int FROM user_card WHERE user_id = $1 AND is_planned IS FALSE),
  (SELECT COUNT(*)::int FROM watchlist_entry WHERE user_id = $1),
  (SELECT COUNT(*)::int FROM user_card WHERE user_id = $1 AND is_favorite IS TRUE),
  (SELECT COUNT(*)::int FROM "user")`
	var cards, watchlist, favorites, members int
	err := pool.QueryRow(ctx, q, userID).Scan(&cards, &watchlist, &favorites, &members)
	if err != nil {
		return ProfileCounts{}, err
	}
	friends := members - 1
	if friends < 0 {
		friends = 0
	}
	return ProfileCounts{
		MovieCards:     cards,
		WatchlistFilms: watchlist,
		Favorites:      favorites,
		Friends:        friends,
	}, nil
}