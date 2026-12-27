package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// MyProfile matches MyProfileResponse.
type MyProfile struct {
	ID              uuid.UUID `json:"id"`
	TelegramUserID  int64     `json:"telegram_user_id"`
	Username        *string   `json:"username"`
	FirstName       *string   `json:"first_name"`
	LastName        *string   `json:"last_name"`
	PhotoURL        *string   `json:"photo_url"`
	LanguageCode    *string   `json:"language_code"`
	ProfileSlug     string    `json:"profile_slug"`
	DisplayName     *string   `json:"display_name"`
	CardsCount      int       `json:"cards_count"`
	FavoritesCount  int       `json:"favorites_count"`
	WatchlistCount  int       `json:"watchlist_count"`
	FriendsCount    int       `json:"friends_count"`
	FollowersCount  int       `json:"followers_count"`
	FollowingCount  int       `json:"following_count"`
	ShowcaseFilmIDs []int     `json:"showcase_film_ids"`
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
	me, err := db.New(pool).GetUserMeProfileByID(ctx, pgconv.UUID(userID))
	if err != nil {
		return MyProfile{}, err
	}
	lang := pgconv.TextPtr(me.LanguageCode)
	showcase, err := ListShowcaseFilmIDs(ctx, pool, userID)
	if err != nil {
		return MyProfile{}, err
	}
	return MyProfile{
		ID:              u.ID,
		TelegramUserID:  me.TelegramUserID,
		Username:        u.Username,
		FirstName:       u.FirstName,
		LastName:        u.LastName,
		PhotoURL:        u.PhotoURL,
		LanguageCode:    lang,
		ProfileSlug:     u.ProfileSlug,
		DisplayName:     u.DisplayName,
		CardsCount:      counts.MovieCards,
		FavoritesCount:  counts.Favorites,
		WatchlistCount:  counts.WatchlistFilms,
		FriendsCount:    counts.Friends,
		FollowersCount:  counts.FollowersCount,
		FollowingCount:  counts.FollowingCount,
		ShowcaseFilmIDs: showcase,
	}, nil
}
