package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ShelfPhysics matches ShelfPhysicsResponse.
type ShelfPhysics struct {
	Mode         string `json:"mode"`
	StreakLength int    `json:"streak_length"`
}

// ComputeShelfPhysics mirrors ComputeShelfPhysicsService.
func ComputeShelfPhysics(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ShelfPhysics, error) {
	rows, err := pool.Query(ctx, `
SELECT uc.rating
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
ORDER BY COALESCE(uc.completed_at, uc.created_at) DESC, uc.id DESC
LIMIT 5`, userID)
	if err != nil {
		return ShelfPhysics{}, err
	}
	defer rows.Close()

	var ratings []float64
	for rows.Next() {
		var r float64
		if err := rows.Scan(&r); err != nil {
			return ShelfPhysics{}, err
		}
		ratings = append(ratings, r)
	}
	if err := rows.Err(); err != nil {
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
