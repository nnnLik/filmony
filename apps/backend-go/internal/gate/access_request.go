package gate

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound when gate_access_request row is missing.
var ErrNotFound = errors.New("gate access request not found")

// StatusResponse matches GateStatusResponse.
type StatusResponse struct {
	GateRequestID   string  `json:"gate_request_id"`
	TelegramUserID  int64   `json:"telegram_user_id"`
	Username        *string `json:"username"`
	FirstName       *string `json:"first_name"`
	LastName        *string `json:"last_name"`
	PhotoURL        *string `json:"photo_url"`
	LanguageCode    *string `json:"language_code"`
	CoolRequestedAt *string `json:"cool_requested_at"`
}

// GetStatusByID loads gate row and maps to API response.
func GetStatusByID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (StatusResponse, error) {
	var row struct {
		id             uuid.UUID
		telegramUserID int64
		username       *string
		firstName      *string
		lastName       *string
		photoURL       *string
		languageCode   *string
		coolRequested  *time.Time
	}
	err := pool.QueryRow(ctx, `
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code, cool_requested_at
FROM gate_access_request WHERE id = $1`, id).Scan(
		&row.id, &row.telegramUserID, &row.username, &row.firstName, &row.lastName,
		&row.photoURL, &row.languageCode, &row.coolRequested,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StatusResponse{}, ErrNotFound
		}
		return StatusResponse{}, err
	}
	var cool *string
	if row.coolRequested != nil {
		formatted := row.coolRequested.UTC().Format(time.RFC3339)
		cool = &formatted
	}
	return StatusResponse{
		GateRequestID:   row.id.String(),
		TelegramUserID:  row.telegramUserID,
		Username:        row.username,
		FirstName:       row.firstName,
		LastName:        row.lastName,
		PhotoURL:        row.photoURL,
		LanguageCode:    row.languageCode,
		CoolRequestedAt: cool,
	}, nil
}
