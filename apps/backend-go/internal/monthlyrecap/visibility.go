package monthlyrecap

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// IsHidden reports whether the month recap is hidden from public viewers (no row => false).
func IsHidden(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int) (bool, error) {
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return false, ErrInvalidMonth
	}
	hidden, err := db.New(pool).GetMonthlyRecapVisibility(ctx, db.GetMonthlyRecapVisibilityParams{
		UserID: pgconv.UUID(userID),
		Year:   int32(year),
		Month:  int32(month),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return hidden, nil
}

// SetHidden updates visibility for a month that has recap activity.
func SetHidden(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int, hidden bool) error {
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return ErrInvalidMonth
	}
	start, end := MonthBounds(year, month)
	stats, err := db.New(pool).GetMonthlyRecapPreviousPeriodStats(ctx, db.GetMonthlyRecapPreviousPeriodStatsParams{
		UserID:        pgconv.UUID(userID),
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return err
	}
	if stats.RatedCount == 0 {
		return ErrNotFound
	}
	return db.New(pool).UpsertMonthlyRecapVisibility(ctx, db.UpsertMonthlyRecapVisibilityParams{
		UserID:   pgconv.UUID(userID),
		Year:     int32(year),
		Month:    int32(month),
		IsHidden: hidden,
	})
}
