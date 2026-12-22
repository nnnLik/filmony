package profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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

func ts(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func loadActivityDistribution(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	start, end time.Time,
	categoryID *int,
) ([]ActivityDayCount, error) {
	queries := db.New(pool)
	uid := pgconv.UUID(userID)
	endExclusive := end.AddDate(0, 0, 1)
	var out []ActivityDayCount
	if categoryID != nil {
		categoryID32, err := safeint.Int32FromInt(*categoryID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListActivityDistributionByUserAndCategory(ctx, db.ListActivityDistributionByUserAndCategoryParams{
			UserID:             uid,
			CompletedAt:        ts(start),
			CompletedAt_2:      ts(endExclusive),
			UserCardCategoryID: categoryID32,
		})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.Day.Valid {
				out = append(out, ActivityDayCount{Date: formatDate(row.Day.Time), Count: int(row.Column2)})
			}
		}
	} else {
		rows, err := queries.ListActivityDistributionByUser(ctx, db.ListActivityDistributionByUserParams{
			UserID:        uid,
			CompletedAt:   ts(start),
			CompletedAt_2: ts(endExclusive),
		})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.Day.Valid {
				out = append(out, ActivityDayCount{Date: formatDate(row.Day.Time), Count: int(row.Column2)})
			}
		}
	}
	if out == nil {
		out = []ActivityDayCount{}
	}
	return out, nil
}
