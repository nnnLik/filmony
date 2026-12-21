package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// Profile is the public user shape returned by GET /api/me (matches Python UserResponse).
type Profile struct {
	ID             uuid.UUID `json:"id"`
	TelegramUserID int64     `json:"telegram_user_id"`
	Username       *string   `json:"username"`
	FirstName      *string   `json:"first_name"`
	LastName       *string   `json:"last_name"`
	PhotoURL       *string   `json:"photo_url"`
	LanguageCode   *string   `json:"language_code"`
}

var ErrNotFound = errors.New("user not found")

// GetByID loads a user row by primary key.
func GetByID(ctx context.Context, queries *db.Queries, id uuid.UUID) (Profile, error) {
	row, err := queries.GetUserMeProfileByID(ctx, pgconv.UUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		ID:             pgconv.FromUUID(row.ID),
		TelegramUserID: row.TelegramUserID,
		Username:       pgconv.TextPtr(row.Username),
		FirstName:      pgconv.TextPtr(row.FirstName),
		LastName:       pgconv.TextPtr(row.LastName),
		PhotoURL:       pgconv.TextPtr(row.PhotoUrl),
		LanguageCode:   pgconv.TextPtr(row.LanguageCode),
	}, nil
}
