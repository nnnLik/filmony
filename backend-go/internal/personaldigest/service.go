package personaldigest

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// BuildWeeklyJSON returns weekly personal digest JSON (latest complete ISO week when periodKey empty).
func BuildWeeklyJSON(ctx context.Context, userID uuid.UUID, periodKey string) (json.RawMessage, error) {
	raw, err := runWeeklyDigestPython(ctx, userID, periodKey)
	if err != nil {
		return nil, err
	}
	if !json.Valid(raw) {
		return nil, ErrNotFound
	}
	return json.RawMessage(raw), nil
}

// BuildLatestWeeklyJSON is GET /api/me/digest/week/latest.
func BuildLatestWeeklyJSON(ctx context.Context, userID uuid.UUID) (json.RawMessage, error) {
	return BuildWeeklyJSON(ctx, userID, "")
}