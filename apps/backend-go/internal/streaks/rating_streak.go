package streaks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CurrentRatingStreak mirrors services.streaks.compute_current_rating_streak.
func CurrentRatingStreak(days map[time.Time]struct{}, todayUTC time.Time) int {
	anchor := todayUTC
	if _, ok := days[todayUTC]; !ok {
		anchor = todayUTC.AddDate(0, 0, -1)
	}
	if _, ok := days[anchor]; !ok {
		return 0
	}
	streak := 0
	day := anchor
	for {
		if _, ok := days[day]; !ok {
			break
		}
		streak++
		day = day.AddDate(0, 0, -1)
	}
	return streak
}

// MyCurrent loads distinct UTC rating days for one user and returns current streak.
func MyCurrent(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, todayUTC time.Time) (int, error) {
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
	today := time.Date(todayUTC.Year(), todayUTC.Month(), todayUTC.Day(), 0, 0, 0, 0, time.UTC)
	return CurrentRatingStreak(days, today), nil
}
