package personaldigest

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// BuildWeeklyJSON returns weekly personal digest JSON (native builder not yet ported).
func BuildWeeklyJSON(ctx context.Context, userID uuid.UUID, periodKey string) (json.RawMessage, error) {
	_ = ctx
	_ = userID
	_ = periodKey
	return nil, ErrNotFound
}

// BuildLatestWeeklyJSON is GET /api/me/digest/week/latest.
func BuildLatestWeeklyJSON(ctx context.Context, userID uuid.UUID) (json.RawMessage, error) {
	return BuildWeeklyJSON(ctx, userID, "")
}