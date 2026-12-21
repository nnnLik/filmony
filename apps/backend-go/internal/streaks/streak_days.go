package streaks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

func loadRatingStreakDays(ctx context.Context, queries *db.Queries, userID uuid.UUID) (map[time.Time]struct{}, error) {
	rows, err := queries.ListRatingStreakDaysByUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	days := map[time.Time]struct{}{}
	for _, d := range rows {
		if t, ok := utcDayFromPgDate(d); ok {
			days[t] = struct{}{}
		}
	}
	return days, nil
}

func utcDayFromPgDate(d pgtype.Date) (time.Time, bool) {
	if !d.Valid {
		return time.Time{}, false
	}
	t := d.Time
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}
