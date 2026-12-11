package catalog

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CommunityStats for a film's rated cards.
type CommunityStats struct {
	AvgRating     *float64
	RatingsCount  int
}

// StatsForFilmID matches GetCatalogCommunityStatsService.execute_for_film_id.
func StatsForFilmID(ctx context.Context, pool *pgxpool.Pool, filmID int) (CommunityStats, error) {
	const q = `
SELECT AVG(rating), COUNT(*)
FROM user_card
WHERE film_id = $1 AND is_planned IS FALSE AND rating >= 1`
	var avg *float64
	var cnt int64
	err := pool.QueryRow(ctx, q, filmID).Scan(&avg, &cnt)
	if err != nil {
		return CommunityStats{}, err
	}
	var rounded *float64
	if avg != nil && cnt > 0 {
		r := math.Round(*avg*10) / 10
		rounded = &r
	}
	return CommunityStats{AvgRating: rounded, RatingsCount: int(cnt)}, nil
}