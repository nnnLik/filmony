package yearrecap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PrecomputeOptions mirrors manage_precompute_year_recaps.py flags.
type PrecomputeOptions struct {
	Year             int
	DryRun           bool
	Limit            *int
	Force            bool
	TelegramUserID   *int64
	Sleep            time.Duration
	Logger           *slog.Logger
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
	for i, userID := range userIDs {
		if opt.Force {
			if opt.DryRun {
				log.Info("[dry-run] would delete snapshot", "user_id", userID, "year", opt.Year)
			} else {
				_, err := pool.Exec(ctx, `DELETE FROM year_recap_snapshot WHERE user_id = $1 AND year = $2`, userID, opt.Year)
				if err != nil {
					stats.Errors++
					log.Error("delete snapshot failed", "user_id", userID, "err", err)
					continue
				}
			}
		}
		var existing int
		err := pool.QueryRow(ctx, `
SELECT 1 FROM year_recap_snapshot WHERE user_id = $1 AND year = $2 LIMIT 1`, userID, opt.Year).Scan(&existing)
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
	q := `
SELECT DISTINCT u.id
FROM "user" u
JOIN user_card uc ON uc.user_id = u.id
WHERE uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND COALESCE(uc.completed_at, uc.created_at) >= $1
  AND COALESCE(uc.completed_at, uc.created_at) < $2`
	args := []any{start, end}
	argn := 3
	if telegramUserID != nil {
		q += fmt.Sprintf(` AND u.telegram_user_id = $%d`, argn)
		args = append(args, *telegramUserID)
		argn++
	}
	q += ` ORDER BY u.id ASC`
	if limit != nil {
		q += fmt.Sprintf(` LIMIT $%d`, argn)
		args = append(args, *limit)
	}
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}