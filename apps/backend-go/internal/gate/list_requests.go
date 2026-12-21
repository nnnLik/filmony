package gate

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
func ListAccessRequests(ctx context.Context, pool *pgxpool.Pool) (AccessRequestList, error) {
	rows, err := pool.Query(ctx, `
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code,
       cool_requested_at, created_at
FROM gate_access_request
ORDER BY created_at ASC`)
	if err != nil {
		return AccessRequestList{}, err
	}
	defer rows.Close()
	items := make([]AccessRequestItem, 0)
	for rows.Next() {
		var it AccessRequestItem
		var cool *time.Time
		var created time.Time
		if err := rows.Scan(
			&it.ID, &it.TelegramUserID, &it.Username, &it.FirstName, &it.LastName,
			&it.PhotoURL, &it.LanguageCode, &cool, &created,
		); err != nil {
			return AccessRequestList{}, err
		}
		if cool != nil {
			s := cool.UTC().Format(time.RFC3339)
			it.CoolRequestedAt = &s
		}
		it.CreatedAt = created.UTC().Format(time.RFC3339)
		items = append(items, it)
	}
	if items == nil {
		items = []AccessRequestItem{}
	}
	return AccessRequestList{Items: items}, rows.Err()
}
