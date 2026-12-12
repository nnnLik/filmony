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
