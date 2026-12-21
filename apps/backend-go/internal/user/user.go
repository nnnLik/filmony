package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
func GetByID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (Profile, error) {
	const q = `
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user"
WHERE id = $1`
	var p Profile
	err := pool.QueryRow(ctx, q, id).Scan(
		&p.ID,
		&p.TelegramUserID,
		&p.Username,
		&p.FirstName,
		&p.LastName,
		&p.PhotoURL,
		&p.LanguageCode,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	return p, nil
}
