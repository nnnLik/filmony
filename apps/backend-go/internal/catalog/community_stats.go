package catalog

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// CommunityStats for a film's rated cards.
type CommunityStats struct {
	AvgRating    *float64
	RatingsCount int
}

// StatsForFilmID matches GetCatalogCommunityStatsService.execute_for_film_id.
func StatsForFilmID(ctx context.Context, pool *pgxpool.Pool, filmID int) (CommunityStats, error) {
	row, err := db.New(pool).GetCatalogCommunityRatingStatsForFilm(ctx, pgtype.Int4{Int32: int32(filmID), Valid: true})
	if err != nil {
		return CommunityStats{}, err
	}
	var rounded *float64
	if row.RatingsCount > 0 {
		r := math.Round(row.AvgRating*10) / 10
		rounded = &r
	}
	return CommunityStats{AvgRating: rounded, RatingsCount: int(row.RatingsCount)}, nil
}
