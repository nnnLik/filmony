package monthlyrecap

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BuildJSON loads monthly recap JSON (native builder not yet ported).
func BuildJSON(ctx context.Context, userID uuid.UUID, year, month int) (json.RawMessage, error) {
	_ = ctx
	_ = userID
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return nil, ErrInvalidMonth
	}
	return nil, ErrNotFound
}

// BuildLatestJSON uses the latest complete calendar month (UTC).
func BuildLatestJSON(ctx context.Context, userID uuid.UUID) (json.RawMessage, error) {
	y, m := PreviousCompleteMonth(time.Now().UTC())
	return BuildJSON(ctx, userID, y, m)
}