package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type userRow struct {
	ID          uuid.UUID
	ProfileSlug string
	Username    *string
	FirstName   *string
	LastName    *string
	PhotoURL    *string
	DisplayName *string
}

// UserExists returns whether the user id is present.
func UserExists(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (bool, error) {
	_, err := db.New(pool).UserExistsByID(ctx, pgconv.UUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func loadUserRow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (userRow, error) {
	row, err := db.New(pool).GetUserProfileRowByID(ctx, pgconv.UUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return userRow{}, ErrNotFound
	}
	if err != nil {
		return userRow{}, err
	}
	return userRow{
		ID:          pgconv.FromUUID(row.ID),
		ProfileSlug: row.ProfileSlug,
		Username:    pgconv.TextPtr(row.Username),
		FirstName:   pgconv.TextPtr(row.FirstName),
		LastName:    pgconv.TextPtr(row.LastName),
		PhotoURL:    pgconv.TextPtr(row.PhotoUrl),
		DisplayName: pgconv.TextPtr(row.DisplayName),
	}, nil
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
	showcase, err := ListShowcaseFilms(ctx, pool, userID)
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
		CardsCount:         counts.MovieCards,
		FavoritesCount:     counts.Favorites,
		WatchlistCount:     counts.WatchlistFilms,
		FriendsCount:       counts.Friends,
		FollowersCount:     counts.FollowersCount,
		FollowingCount:     counts.FollowingCount,
		PinnedAchievements: pinned,
		RarestAchievement:  rarest,
		ShowcaseFilms:      showcase,
	}, nil
}
