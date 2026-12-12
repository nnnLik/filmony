package streaks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CurrentAt loads rating streak as of anchor day (UTC), matching batch_user_rating_streaks.
func CurrentAt(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, anchorDay time.Time) (int, error) {
	const q = `
SELECT DISTINCT (timezone('UTC', completed_at))::date AS streak_day
FROM user_card
WHERE user_id = $1
  AND is_planned IS FALSE
  AND rating >= 1
  AND completed_at IS NOT NULL`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	days := map[time.Time]struct{}{}
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return 0, err
		}
		days[d.UTC().Truncate(24*time.Hour)] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	anchor := time.Date(anchorDay.Year(), anchorDay.Month(), anchorDay.Day(), 0, 0, 0, 0, time.UTC)
	return CurrentRatingStreak(days, anchor), nil
}
