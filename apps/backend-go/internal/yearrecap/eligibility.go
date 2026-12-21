package yearrecap

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

func tsUTC(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t, Valid: true}
}

const minYearRecapFilms = 10

func yearBounds(year int) (time.Time, time.Time) {
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	return start, end
}

// IsEligible checks whether user has enough rated films in the calendar year.
func IsEligible(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int) (bool, error) {
	if year < 2000 || year > 2100 {
		return false, nil
	}
	start, end := yearBounds(year)
	n, err := db.New(pool).CountYearRecapEligibleFilms(ctx, db.CountYearRecapEligibleFilmsParams{
		UserID:      pgconv.UUID(userID),
		CreatedAt:   tsUTC(start),
		CreatedAt_2: tsUTC(end),
	})
	if err != nil {
		return false, err
	}
	return int(n) >= minYearRecapFilms, nil
}
