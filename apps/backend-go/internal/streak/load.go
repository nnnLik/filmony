package streak

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// LoadForUser loads distinct rating days in loc and computes the streak as of now.
func LoadForUser(ctx context.Context, queries *db.Queries, userID uuid.UUID, loc *time.Location, now time.Time) (Result, error) {
	if loc == nil {
		loc = time.UTC
	}
	rows, err := queries.ListRatingStreakDaysByUserTZ(ctx, db.ListRatingStreakDaysByUserTZParams{
		UserID:  pgconv.UUID(userID),
		Column2: loc.String(),
	})
	if err != nil {
		return Result{}, err
	}
	days := make([]time.Time, 0, len(rows))
	for _, row := range rows {
		if t, ok := dayFromPgDate(row); ok {
			days = append(days, t)
		}
	}
	today := CalendarDay(now, loc)
	return Compute(days, today), nil
}

func dayFromPgDate(d pgtype.Date) (time.Time, bool) {
	if !d.Valid {
		return time.Time{}, false
	}
	t := d.Time
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}
