package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ShelfPhysics matches ShelfPhysicsResponse.
type ShelfPhysics struct {
	Mode         string `json:"mode"`
	StreakLength int    `json:"streak_length"`
}

// ComputeShelfPhysics mirrors ComputeShelfPhysicsService.
func ComputeShelfPhysics(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ShelfPhysics, error) {
	ratings, err := db.New(pool).ListRecentRatingsForShelfPhysics(ctx, pgconv.UUID(userID))
	if err != nil {
		return ShelfPhysics{}, err
	}

	low := streakWhile(ratings, func(v float64) bool { return v <= 3 })
	high := streakWhile(ratings, func(v float64) bool { return v >= 9 })
	if low >= 3 {
		return ShelfPhysics{Mode: "slump", StreakLength: low}, nil
	}
	if high >= 3 {
		return ShelfPhysics{Mode: "glow", StreakLength: high}, nil
	}
	return ShelfPhysics{Mode: "neutral", StreakLength: 0}, nil
}

func streakWhile(ratings []float64, pred func(float64) bool) int {
	n := 0
	for _, r := range ratings {
		if !pred(r) {
			break
		}
		n++
	}
	return n
}
