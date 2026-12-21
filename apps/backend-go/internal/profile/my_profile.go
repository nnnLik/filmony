package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MyProfile matches MyProfileResponse.
type MyProfile struct {
	ID             uuid.UUID `json:"id"`
	TelegramUserID int64     `json:"telegram_user_id"`
	Username       *string   `json:"username"`
	FirstName      *string   `json:"first_name"`
	LastName       *string   `json:"last_name"`
	PhotoURL       *string   `json:"photo_url"`
	LanguageCode   *string   `json:"language_code"`
	ProfileSlug    string    `json:"profile_slug"`
	DisplayName    *string   `json:"display_name"`
	Bio            *string   `json:"bio"`
	CardsCount     int       `json:"cards_count"`
	FavoritesCount int       `json:"favorites_count"`
	WatchlistCount int       `json:"watchlist_count"`
	FriendsCount   int       `json:"friends_count"`
	FollowersCount int       `json:"followers_count"`
	FollowingCount int       `json:"following_count"`
}

// GetMyProfile loads the editable profile for GET /api/me/profile.
func GetMyProfile(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (MyProfile, error) {
	u, err := loadUserRow(ctx, pool, userID)
	if err != nil {
		return MyProfile{}, err
	}
	counts, err := LoadProfileCounts(ctx, pool, userID)
	if err != nil {
		return MyProfile{}, err
	}
	var telegramUserID int64
	var lang *string
	err = pool.QueryRow(ctx, `
SELECT telegram_user_id, language_code FROM "user" WHERE id = $1`, userID).Scan(&telegramUserID, &lang)
	if err != nil {
		return MyProfile{}, err
	}
	return MyProfile{
		ID:             u.ID,
		TelegramUserID: telegramUserID,
		Username:       u.Username,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		PhotoURL:       u.PhotoURL,
		LanguageCode:   lang,
		ProfileSlug:    u.ProfileSlug,
		DisplayName:    u.DisplayName,
		Bio:            u.Bio,
		CardsCount:     counts.MovieCards,
		FavoritesCount: counts.Favorites,
		WatchlistCount: counts.WatchlistFilms,
		FriendsCount:   counts.Friends,
		FollowersCount: counts.FollowersCount,
		FollowingCount: counts.FollowingCount,
	}, nil
}
