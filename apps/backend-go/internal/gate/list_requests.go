package gate

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// AccessRequestItem matches GateAccessRequestItem.
type AccessRequestItem struct {
	ID              uuid.UUID `json:"id"`
	TelegramUserID  int64     `json:"telegram_user_id"`
	Username        *string   `json:"username"`
	FirstName       *string   `json:"first_name"`
	LastName        *string   `json:"last_name"`
	PhotoURL        *string   `json:"photo_url"`
	LanguageCode    *string   `json:"language_code"`
	CoolRequestedAt *string   `json:"cool_requested_at"`
	CreatedAt       string    `json:"created_at"`
}

// AccessRequestList matches GateAccessRequestListResponse.
type AccessRequestList struct {
	Items []AccessRequestItem `json:"items"`
}

// ListAccessRequests returns gate rows ordered by created_at (developer admin).
func ListAccessRequests(ctx context.Context, queries *db.Queries) (AccessRequestList, error) {
	rows, err := queries.ListGateAccessRequestsOrdered(ctx)
	if err != nil {
		return AccessRequestList{}, err
	}
	items := make([]AccessRequestItem, 0, len(rows))
	for _, row := range rows {
		it := AccessRequestItem{
			ID:             pgconv.FromUUID(row.ID),
			TelegramUserID: row.TelegramUserID,
			Username:       pgconv.TextPtr(row.Username),
			FirstName:      pgconv.TextPtr(row.FirstName),
			LastName:       pgconv.TextPtr(row.LastName),
			PhotoURL:       pgconv.TextPtr(row.PhotoUrl),
			LanguageCode:   pgconv.TextPtr(row.LanguageCode),
			CreatedAt:      row.CreatedAt.Time.UTC().Format(time.RFC3339),
		}
		if row.CoolRequestedAt.Valid {
			s := row.CoolRequestedAt.Time.UTC().Format(time.RFC3339)
			it.CoolRequestedAt = &s
		}
		items = append(items, it)
	}
	if items == nil {
		items = []AccessRequestItem{}
	}
	return AccessRequestList{Items: items}, nil
}
