package achievements

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RecalculateRarity recomputes holders_count, eligible_users_count, rarity_percent for catalog rows.
func RecalculateRarity(ctx context.Context, pool *pgxpool.Pool, achievementID *int) error {
	var eligible int
	if err := pool.QueryRow(ctx, `
SELECT COUNT(DISTINCT user_id) FROM user_card
WHERE is_planned = false AND rating >= 1 AND film_id IS NOT NULL`).Scan(&eligible); err != nil {
		return err
	}
	now := time.Now().UTC()
	rows, err := pool.Query(ctx, `SELECT id FROM achievement`)
	if achievementID != nil {
		rows, err = pool.Query(ctx, `SELECT id FROM achievement WHERE id = $1`, *achievementID)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		var holders int
		if err := pool.QueryRow(ctx, `SELECT COUNT(DISTINCT user_id) FROM user_achievement WHERE achievement_id = $1`, id).
			Scan(&holders); err != nil {
			return err
		}
		rarity := ComputeRarityPercent(holders, eligible)
		if _, err := pool.Exec(ctx, `
UPDATE achievement SET holders_count = $2, eligible_users_count = $3, rarity_percent = $4, rarity_calculated_at = $5
WHERE id = $1`, id, holders, eligible, rarity, now); err != nil {
			return err
		}
	}
	return rows.Err()
}
