package gate

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
func GetStatusByID(ctx context.Context, queries *db.Queries, id uuid.UUID) (StatusResponse, error) {
	row, err := queries.GetGateAccessRequestByID(ctx, pgconv.UUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StatusResponse{}, ErrNotFound
		}
		return StatusResponse{}, err
	}
	var cool *string
	if row.CoolRequestedAt.Valid {
		formatted := row.CoolRequestedAt.Time.UTC().Format(time.RFC3339)
		cool = &formatted
	}
	return StatusResponse{
		GateRequestID:   pgconv.FromUUID(row.ID).String(),
		TelegramUserID:  row.TelegramUserID,
		Username:        pgconv.TextPtr(row.Username),
		FirstName:       pgconv.TextPtr(row.FirstName),
		LastName:        pgconv.TextPtr(row.LastName),
		PhotoURL:        pgconv.TextPtr(row.PhotoUrl),
		LanguageCode:    pgconv.TextPtr(row.LanguageCode),
		CoolRequestedAt: cool,
	}, nil
}
