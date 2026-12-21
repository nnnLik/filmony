package support

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedCollection inserts an active collection and optional film membership.
func SeedCollection(t *testing.T, pool *pgxpool.Pool, slug, kind, title string, filmIDs []int) int {
	t.Helper()
	ctx := context.Background()
	var collectionID int
	err := pool.QueryRow(ctx, `
INSERT INTO collection (slug, kind, title, is_active, film_count)
VALUES ($1, $2, $3, TRUE, $4)
RETURNING id`, slug, kind, title, len(filmIDs)).Scan(&collectionID)
	if err != nil {
		t.Fatalf("insert collection: %v", err)
	}
	for i, filmID := range filmIDs {
		_, err := pool.Exec(ctx, `
INSERT INTO collection_film (collection_id, film_id, sort_order)
VALUES ($1, $2, $3)`, collectionID, filmID, i)
		if err != nil {
			t.Fatalf("insert collection_film: %v", err)
		}
	}
	return collectionID
}

// SeedCollectionWithCover inserts an active collection with optional cover and director id.
func SeedCollectionWithCover(
	t *testing.T,
	pool *pgxpool.Pool,
	slug, kind, title string,
	filmIDs []int,
	coverURL *string,
	directorKinopoiskID *int,
) int {
	t.Helper()
	ctx := context.Background()
	var collectionID int
	err := pool.QueryRow(ctx, `
INSERT INTO collection (slug, kind, title, is_active, film_count, cover_url, director_kinopoisk_id)
VALUES ($1, $2, $3, TRUE, $4, $5, $6)
RETURNING id`, slug, kind, title, len(filmIDs), coverURL, directorKinopoiskID).Scan(&collectionID)
	if err != nil {
		t.Fatalf("insert collection with cover: %v", err)
	}
	for i, filmID := range filmIDs {
		_, err := pool.Exec(ctx, `
INSERT INTO collection_film (collection_id, film_id, sort_order)
VALUES ($1, $2, $3)`, collectionID, filmID, i)
		if err != nil {
			t.Fatalf("insert collection_film: %v", err)
		}
	}
	return collectionID
}
