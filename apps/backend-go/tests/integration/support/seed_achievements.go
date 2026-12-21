package support

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedAchievement inserts a milestone achievement row for integration tests.
func SeedAchievement(t *testing.T, pool *pgxpool.Pool, slug, kind, family string, tier, target int, metric string) int {
	t.Helper()
	ctx := context.Background()
	var id int
	err := pool.QueryRow(ctx, `
INSERT INTO achievement (
  slug, kind, family_slug, tier, target_value, progress_metric, sort_order, title
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id`, slug, kind, family, tier, target, metric, tier, "Test "+slug).Scan(&id)
	if err != nil {
		t.Fatalf("insert achievement: %v", err)
	}
	return id
}

// UnlockAchievement records a user unlock.
func UnlockAchievement(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, achievementID int) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
INSERT INTO user_achievement (user_id, achievement_id)
VALUES ($1, $2)`, userID, achievementID)
	if err != nil {
		t.Fatalf("unlock achievement: %v", err)
	}
}
