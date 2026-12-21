package support

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedFranchiseFilm inserts a film row with franchise_key set.
func SeedFranchiseFilm(t *testing.T, pool *pgxpool.Pool, kinopoiskID int, title, franchiseKey string, genres []string) int {
	t.Helper()
	ctx := context.Background()
	var filmID int
	err := pool.QueryRow(ctx, `
INSERT INTO film (kinopoisk_id, title, year, genres, franchise_key)
VALUES ($1, $2, 2015, $3, $4)
RETURNING id`, kinopoiskID, title, genres, franchiseKey).Scan(&filmID)
	if err != nil {
		t.Fatalf("insert franchise film: %v", err)
	}
	return filmID
}
