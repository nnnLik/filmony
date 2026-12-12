package monthlyrecap

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BuildJSON loads monthly recap JSON via the Python builder bridge (parity with FastAPI).
func BuildJSON(ctx context.Context, userID uuid.UUID, year, month int) (json.RawMessage, error) {
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return nil, ErrInvalidMonth
	}
	raw, err := runMonthlyRecapPython(ctx, userID, year, month)
	if err != nil {
		return nil, err
	}
	if !json.Valid(raw) {
		return nil, ErrNotFound
	}
	return json.RawMessage(raw), nil
}

// BuildLatestJSON uses the latest complete calendar month (UTC).
func BuildLatestJSON(ctx context.Context, userID uuid.UUID) (json.RawMessage, error) {
	y, m := PreviousCompleteMonth(time.Now().UTC())
	return BuildJSON(ctx, userID, y, m)
}