package monthlyrecap

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BuildJSON loads monthly recap JSON via native builder.
func BuildJSON(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int) (json.RawMessage, error) {
	return BuildNative(ctx, pool, userID, year, month)
}

// BuildLatestJSON uses the previous complete calendar month (UTC).
func BuildLatestJSON(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (json.RawMessage, error) {
	y, m := PreviousCompleteMonth(time.Now().UTC())
	return BuildJSON(ctx, pool, userID, y, m)
}

// BuildPublicJSON returns recap JSON for another user when visible (viewer may be nil).
func BuildPublicJSON(ctx context.Context, pool *pgxpool.Pool, targetID uuid.UUID, year, month *int, viewerID *uuid.UUID) (json.RawMessage, error) {
	var y, m int
	if year == nil || month == nil {
		y, m = PreviousCompleteMonth(time.Now().UTC())
	} else {
		y, m = *year, *month
	}
	isOwner := viewerID != nil && *viewerID == targetID
	hidden, err := IsHidden(ctx, pool, targetID, y, m)
	if err != nil {
		return nil, err
	}
	if hidden && !isOwner {
		return nil, ErrNotFound
	}
	return BuildJSON(ctx, pool, targetID, y, m)
}
