package profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const heatmapWindowDays = 30
const activityInsightWindowDays = 180

func formatDate(d time.Time) string {
	return d.UTC().Format("2006-01-02")
}

func heatmapDateWindow(today time.Time) (time.Time, time.Time) {
	end := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	start := end.AddDate(0, 0, -(heatmapWindowDays - 1))
	return start, end
}

func loadActivityDistribution(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	start, end time.Time,
	categoryID *int,
) ([]ActivityDayCount, error) {
	args := []any{userID, start, end.AddDate(0, 0, 1)}
	categorySQL := ""
	if categoryID != nil {
		categorySQL = " AND uc.user_card_category_id = $4"
		args = append(args, *categoryID)
	}
	q := `
SELECT (COALESCE(uc.completed_at, uc.created_at) AT TIME ZONE 'UTC')::date AS day, COUNT(*)::int
FROM user_card uc
WHERE uc.user_id = $1
  AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3` + categorySQL + `
GROUP BY day
ORDER BY day`
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActivityDayCount
	for rows.Next() {
		var day time.Time
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		out = append(out, ActivityDayCount{Date: formatDate(day), Count: count})
	}
	if out == nil {
		out = []ActivityDayCount{}
	}
	return out, rows.Err()
}
