package collections

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RefreshProgressForFilm updates progress for every collection containing the film.
func RefreshProgressForFilm(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, filmID int, unlockAchievements bool) error {
	rows, err := pool.Query(ctx, `SELECT collection_id FROM collection_film WHERE film_id = $1`, filmID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var collectionID int
		if err := rows.Scan(&collectionID); err != nil {
			return err
		}
		if err := refreshUserCollectionProgress(ctx, pool, userID, collectionID, unlockAchievements); err != nil {
			return err
		}
	}
	return rows.Err()
}

func refreshUserCollectionProgress(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, collectionID int, unlockAchievements bool) error {
	var total int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM collection_film WHERE collection_id = $1`, collectionID).Scan(&total); err != nil {
		return err
	}
	var rated int
	err := pool.QueryRow(ctx, `
SELECT COUNT(DISTINCT cf.film_id)::int
FROM collection_film cf
JOIN user_card uc ON uc.film_id = cf.film_id
WHERE cf.collection_id = $1
  AND uc.user_id = $2
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1`, collectionID, userID).Scan(&rated)
	if err != nil {
		return err
	}

	var existingCompleted *time.Time
	_ = pool.QueryRow(ctx, `
SELECT completed_at FROM user_collection_progress
WHERE user_id = $1 AND collection_id = $2`, userID, collectionID).Scan(&existingCompleted)

	now := time.Now().UTC()
	completedAt := resolveCompletedAt(rated, total, existingCompleted, now)
	newlyCompleted := existingCompleted == nil && completedAt != nil

	_, err = pool.Exec(ctx, `
INSERT INTO user_collection_progress (user_id, collection_id, rated_count, total_count, completed_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, collection_id) DO UPDATE SET
  rated_count = EXCLUDED.rated_count,
  total_count = EXCLUDED.total_count,
  completed_at = EXCLUDED.completed_at`,
		userID, collectionID, rated, total, completedAt)
	if err != nil {
		return err
	}

	_ = newlyCompleted
	_ = unlockAchievements
	return nil
}

func resolveCompletedAt(rated, total int, existing *time.Time, now time.Time) *time.Time {
	if existing != nil {
		return existing
	}
	if total > 0 && rated >= total {
		return &now
	}
	return nil
}
