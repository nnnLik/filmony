package streaks

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// CurrentAt loads rating streak as of anchor day (UTC), matching batch_user_rating_streaks.
func CurrentAt(ctx context.Context, queries *db.Queries, userID uuid.UUID, anchorDay time.Time) (int, error) {
	days, err := loadRatingStreakDays(ctx, queries, userID)
	if err != nil {
		return 0, err
	}
	anchor := time.Date(anchorDay.Year(), anchorDay.Month(), anchorDay.Day(), 0, 0, 0, 0, time.UTC)
	return CurrentRatingStreak(days, anchor), nil
}
