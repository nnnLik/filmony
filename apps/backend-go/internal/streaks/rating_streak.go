package streaks

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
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
func MyCurrent(ctx context.Context, queries *db.Queries, userID uuid.UUID, todayUTC time.Time) (int, error) {
	days, err := loadRatingStreakDays(ctx, queries, userID)
	if err != nil {
		return 0, err
	}
	today := time.Date(todayUTC.Year(), todayUTC.Month(), todayUTC.Day(), 0, 0, 0, 0, time.UTC)
	return CurrentRatingStreak(days, today), nil
}
