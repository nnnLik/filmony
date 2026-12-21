package support

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedUserSubscription links follower → following (matches API subscription rows).
func SeedUserSubscription(t *testing.T, pool *pgxpool.Pool, followerID, followingID uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
INSERT INTO user_subscription (follower_user_id, following_user_id)
VALUES ($1, $2)`, followerID, followingID)
	if err != nil {
		t.Fatalf("subscription: %v", err)
	}
}
