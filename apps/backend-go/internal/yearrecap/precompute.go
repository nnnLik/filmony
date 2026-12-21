package yearrecap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// PrecomputeOptions mirrors manage_precompute_year_recaps.py flags.
type PrecomputeOptions struct {
	Year           int
	DryRun         bool
	Limit          *int
	Force          bool
	TelegramUserID *int64
	Sleep          time.Duration
	Logger         *slog.Logger
}

// PrecomputeStats counters for a batch run.
type PrecomputeStats struct {
	Built   int
	Skipped int
	Missing int
	Errors  int
}

// RunPrecompute builds or refreshes year recap snapshots for active users in a year.
func RunPrecompute(ctx context.Context, pool *pgxpool.Pool, opt PrecomputeOptions) (PrecomputeStats, error) {
	log := opt.Logger
	if log == nil {
		log = slog.Default()
	}
	if opt.Year < 2000 || opt.Year > 2100 {
		return PrecomputeStats{}, fmt.Errorf("invalid year %d", opt.Year)
	}
	userIDs, err := userIDsForPrecompute(ctx, pool, opt.Year, opt.Limit, opt.TelegramUserID)
	if err != nil {
		return PrecomputeStats{}, err
	}
	log.Info("year recap precompute",
		"year", opt.Year,
		"users", len(userIDs),
		"dry_run", opt.DryRun,
		"force", opt.Force,
	)
	var stats PrecomputeStats
	q := db.New(pool)
	for i, userID := range userIDs {
		if opt.Force {
			if opt.DryRun {
				log.Info("[dry-run] would delete snapshot", "user_id", userID, "year", opt.Year)
			} else {
				err := q.DeleteYearRecapSnapshotByUserAndYear(ctx, db.DeleteYearRecapSnapshotByUserAndYearParams{
					UserID: pgconv.UUID(userID),
					Year:   int32(opt.Year),
				})
				if err != nil {
					stats.Errors++
					log.Error("delete snapshot failed", "user_id", userID, "err", err)
					continue
				}
			}
		}
		_, err := q.YearRecapSnapshotExists(ctx, db.YearRecapSnapshotExistsParams{
			UserID: pgconv.UUID(userID),
			Year:   int32(opt.Year),
		})
		hasExisting := !errors.Is(err, pgx.ErrNoRows) && err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			stats.Errors++
			log.Error("lookup snapshot failed", "user_id", userID, "err", err)
			continue
		}
		if hasExisting && !opt.Force {
			stats.Skipped++
			if (i+1)%50 == 0 {
				log.Info("progress", "index", i+1, "total", len(userIDs), "built", stats.Built, "skipped", stats.Skipped, "missing", stats.Missing)
			}
			continue
		}
		if opt.DryRun {
			log.Info("[dry-run] would build recap", "user_id", userID, "year", opt.Year)
			stats.Built++
			continue
		}
		_, err = GetOrBuild(ctx, pool, userID, opt.Year)
		if err != nil {
			if err == ErrNotFound {
				stats.Missing++
				log.Warn("no recap data", "user_id", userID, "year", opt.Year)
			} else {
				stats.Errors++
				log.Error("build failed", "user_id", userID, "year", opt.Year, "err", err)
			}
			continue
		}
		stats.Built++
		if (i+1)%25 == 0 || i+1 == len(userIDs) {
			log.Info("progress", "index", i+1, "total", len(userIDs),
				"built", stats.Built, "skipped", stats.Skipped, "missing", stats.Missing, "errors", stats.Errors)
		}
		if opt.Sleep > 0 {
			select {
			case <-ctx.Done():
				return stats, ctx.Err()
			case <-time.After(opt.Sleep):
			}
		}
	}
	log.Info("year recap precompute done",
		"built", stats.Built, "skipped", stats.Skipped, "missing", stats.Missing, "errors", stats.Errors)
	return stats, nil
}

func userIDsForPrecompute(ctx context.Context, pool *pgxpool.Pool, year int, limit *int, telegramUserID *int64) ([]uuid.UUID, error) {
	start, end := yearBounds(year)
	q := db.New(pool)
	params := db.ListYearRecapPrecomputeUserIDsParams{
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
	}
	var pgRows []pgtype.UUID
	var err error
	switch {
	case telegramUserID != nil && limit != nil:
		pgRows, err = q.ListYearRecapPrecomputeUserIDsByTelegramWithLimit(ctx, db.ListYearRecapPrecomputeUserIDsByTelegramWithLimitParams{
			CompletedAt:    params.CompletedAt,
			CompletedAt_2:  params.CompletedAt_2,
			TelegramUserID: *telegramUserID,
			Limit:          int32(*limit),
		})
	case telegramUserID != nil:
		pgRows, err = q.ListYearRecapPrecomputeUserIDsByTelegram(ctx, db.ListYearRecapPrecomputeUserIDsByTelegramParams{
			CompletedAt:    params.CompletedAt,
			CompletedAt_2:  params.CompletedAt_2,
			TelegramUserID: *telegramUserID,
		})
	case limit != nil:
		pgRows, err = q.ListYearRecapPrecomputeUserIDsWithLimit(ctx, db.ListYearRecapPrecomputeUserIDsWithLimitParams{
			CompletedAt:   params.CompletedAt,
			CompletedAt_2: params.CompletedAt_2,
			Limit:         int32(*limit),
		})
	default:
		pgRows, err = q.ListYearRecapPrecomputeUserIDs(ctx, params)
	}
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(pgRows))
	for i, id := range pgRows {
		ids[i] = pgconv.FromUUID(id)
	}
	return ids, nil
}
