package monthlyrecap

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/ratingcontrast"
)

const (
	returnGapDays    = 60
	recordMinRated   = 5
	contrastMinFilms = 3
)

func monthlyContrast(rows []ratingcontrast.Row) *RatingContrast {
	ins := ratingcontrast.Compute(rows)
	if ins.ComparedCount < contrastMinFilms {
		return nil
	}
	out := &RatingContrast{
		ComparedCount:    ins.ComparedCount,
		AgreementPercent: ins.AgreementPercent,
		Source:           "kinopoisk",
		HigherCount:      ins.KinopoiskHigherCount,
		LowerCount:       ins.KinopoiskLowerCount,
		AvgDelta:         ins.AvgDeltaKinopoisk,
	}
	if ins.KinopoiskComparedCount == 0 {
		out.Source = "imdb"
		out.HigherCount = ins.IMDBHigherCount
		out.LowerCount = ins.IMDBLowerCount
		out.AvgDelta = ins.AvgDeltaIMDB
	}
	return out
}

func historySignals(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, monthStart time.Time, totalRated int, firstRatedAt time.Time) (*int, bool, bool, error) {
	q := db.New(pool)
	prevAt, err := q.GetMonthlyRecapPreviousRatedAt(ctx, db.GetMonthlyRecapPreviousRatedAtParams{
		UserID:      pgconv.UUID(userID),
		CompletedAt: pgtype.Timestamptz{Time: monthStart, Valid: true},
	})
	var daysSince *int
	isReturn := false
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, false, err
		}
	} else if prevAt.Valid && !firstRatedAt.IsZero() {
		gap := int(firstRatedAt.Sub(prevAt.Time.UTC()).Hours() / 24)
		if gap < 0 {
			gap = 0
		}
		daysSince = &gap
		isReturn = gap >= returnGapDays
	}

	months, err := q.ListMonthlyRecapHistoryMonthCounts(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, false, false, err
	}
	maxBefore := 0
	monthsWithRatings := 0
	for _, row := range months {
		monthsWithRatings++
		if !row.MonthStart.Valid {
			continue
		}
		start := row.MonthStart.Time.UTC()
		if start.Before(monthStart) && int(row.RatedCount) > maxBefore {
			maxBefore = int(row.RatedCount)
		}
	}
	isRecord := totalRated >= recordMinRated && monthsWithRatings >= 2 && totalRated > maxBefore
	return daysSince, isReturn, isRecord, nil
}
