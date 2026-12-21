package yearrecap

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
	const q = `
SELECT COUNT(*)
FROM user_card uc
WHERE uc.user_id = $1
  AND uc.is_planned = false
  AND uc.rating >= 1
  AND uc.created_at >= $2
  AND uc.created_at < $3
  AND uc.film_id IS NOT NULL`
	var n int
	if err := pool.QueryRow(ctx, q, userID, start, end).Scan(&n); err != nil {
		return false, err
	}
	return n >= minYearRecapFilms, nil
}
