package support

import (
	"context"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// SeedRatedFilm creates film + catalog_item + user_card like test_catalog_browse _seed_rated_film.
func SeedRatedFilm(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, kinopoiskID int, title string, genres []string, directorKP int, directorName string) int {
	t.Helper()
	ctx := context.Background()
	var filmID int
	err := pool.QueryRow(ctx, `
INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name)
VALUES ($1, $2, 2012, $3, $4, $5)
RETURNING id`, kinopoiskID, title, genres, directorKP, directorName).Scan(&filmID)
	if err != nil {
		t.Fatalf("insert film: %v", err)
	}
	var catalogID int
	err = pool.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
RETURNING id`, strconv.Itoa(kinopoiskID), filmID).Scan(&catalogID)
	if err != nil {
		t.Fatalf("insert catalog: %v", err)
	}
	var catID int
	err = pool.QueryRow(ctx, `
INSERT INTO user_card_category (user_id, name)
VALUES ($1, 'Основная')
RETURNING id`, userID).Scan(&catID)
	if err != nil {
		t.Fatalf("insert category: %v", err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO user_card (
  user_id, film_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id
)
VALUES ($1, $2, $3, 'kinopoisk', $4, 8.0, 'alone', 'relax', 'enjoyed', '', $5)`,
		userID, filmID, catalogID, catID, strconv.Itoa(kinopoiskID))
	if err != nil {
		t.Fatalf("insert card: %v", err)
	}
	return filmID
}

// SeedFilm inserts a film row (no user card).
func SeedFilm(t *testing.T, pool *pgxpool.Pool, kinopoiskID int, title string, genres []string, directorKP int, directorName string) int {
	t.Helper()
	ctx := context.Background()
	var filmID int
	err := pool.QueryRow(ctx, `
INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name)
VALUES ($1, $2, 2010, $3, $4, $5)
RETURNING id`, kinopoiskID, title, genres, directorKP, directorName).Scan(&filmID)
	if err != nil {
		t.Fatalf("insert film: %v", err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)`, strconv.Itoa(kinopoiskID), filmID)
	if err != nil {
		t.Fatalf("insert catalog: %v", err)
	}
	return filmID
}

// SeedUserCardRating creates catalog_item + category + user_card for an existing film.
func SeedUserCardRating(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, filmID, kinopoiskID int, rating float64) int {
	t.Helper()
	ctx := context.Background()
	var catalogID int
	err := pool.QueryRow(ctx, `SELECT id FROM catalog_item WHERE film_id = $1 LIMIT 1`, filmID).Scan(&catalogID)
	if err == pgx.ErrNoRows {
		err = pool.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
RETURNING id`, strconv.Itoa(kinopoiskID), filmID).Scan(&catalogID)
		if err != nil {
			t.Fatalf("insert catalog: %v", err)
		}
	} else if err != nil {
		t.Fatalf("lookup catalog: %v", err)
	}
	var catID int
	err = pool.QueryRow(ctx, `
SELECT id FROM user_card_category WHERE user_id = $1 AND name = 'Основная'`, userID).Scan(&catID)
	if err == pgx.ErrNoRows {
		err = pool.QueryRow(ctx, `
INSERT INTO user_card_category (user_id, name)
VALUES ($1, 'Основная')
RETURNING id`, userID).Scan(&catID)
	}
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	var cardID int
	err = pool.QueryRow(ctx, `
INSERT INTO user_card (
  user_id, film_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id
)
VALUES ($1, $2, $3, 'kinopoisk', $4, $5, 'alone', 'relax', 'enjoyed', '', $6)
RETURNING id`,
		userID, filmID, catalogID, catID, rating, strconv.Itoa(kinopoiskID)).Scan(&cardID)
	if err != nil {
		t.Fatalf("insert card: %v", err)
	}
	if err := collections.RefreshProgressForFilm(ctx, db.New(pool), userID, filmID, false); err != nil {
		t.Fatalf("collection progress: %v", err)
	}
	return cardID
}
