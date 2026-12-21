package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRow struct {
	ID          uuid.UUID
	ProfileSlug string
	Username    *string
	FirstName   *string
	LastName    *string
	PhotoURL    *string
	DisplayName *string
	Bio         *string
}

// UserExists returns whether the user id is present.
func UserExists(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (bool, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT 1 FROM "user" WHERE id = $1`, userID).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func loadUserRow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (userRow, error) {
	const q = `
SELECT id, profile_slug, username, first_name, last_name, photo_url, display_name, bio
FROM "user"
WHERE id = $1`
	var u userRow
	err := pool.QueryRow(ctx, q, userID).Scan(
		&u.ID, &u.ProfileSlug, &u.Username, &u.FirstName, &u.LastName,
		&u.PhotoURL, &u.DisplayName, &u.Bio,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return userRow{}, ErrNotFound
	}
	return u, err
}

// GetPublicProfile builds PublicProfileResponse for a user id.
func GetPublicProfile(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (PublicProfile, error) {
	u, err := loadUserRow(ctx, pool, userID)
	if err != nil {
		return PublicProfile{}, err
	}
	counts, err := LoadProfileCounts(ctx, pool, userID)
	if err != nil {
		return PublicProfile{}, err
	}
	pinned, err := ListPinnedAchievements(ctx, pool, userID)
	if err != nil {
		return PublicProfile{}, err
	}
	rarest, err := GetRarestAchievement(ctx, pool, userID)
	if err != nil {
		return PublicProfile{}, err
	}
	return PublicProfile{
		ID:                 u.ID,
		ProfileSlug:        u.ProfileSlug,
		Username:           u.Username,
		FirstName:          u.FirstName,
		LastName:           u.LastName,
		PhotoURL:           u.PhotoURL,
		DisplayName:        u.DisplayName,
		Bio:                u.Bio,
		CardsCount:         counts.MovieCards,
		FavoritesCount:     counts.Favorites,
		WatchlistCount:     counts.WatchlistFilms,
		FriendsCount:       counts.Friends,
		FollowersCount:     counts.FollowersCount,
		FollowingCount:     counts.FollowingCount,
		PinnedAchievements: pinned,
		RarestAchievement:  rarest,
	}, nil
}
