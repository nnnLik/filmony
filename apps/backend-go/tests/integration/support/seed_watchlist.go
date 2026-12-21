package support

import (
	"context"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedWatchlistEntry inserts a watchlist row for the user.
func SeedWatchlistEntry(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, cardID string) int {
	t.Helper()
	ctx := context.Background()
	meta := `{"provider":"kinopoisk","data":{}}`
	var entryID int
	err := pool.QueryRow(ctx, `
INSERT INTO watchlist_entry (user_id, card_id, provider_meta, watch_tag)
VALUES ($1, $2, $3::json, 'watch_later')
RETURNING id`, userID, cardID, meta).Scan(&entryID)
	if err != nil {
		t.Fatalf("insert watchlist_entry: %v", err)
	}
	return entryID
}

// SeedPlannedFilmCard inserts a planned user_card for a film.
func SeedPlannedFilmCard(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, filmID, kinopoiskID int, watchNote string) int {
	t.Helper()
	ctx := context.Background()
	var catID int
	err := pool.QueryRow(ctx, `
INSERT INTO user_card_category (user_id, name) VALUES ($1, 'Позже') RETURNING id`, userID).Scan(&catID)
	if err != nil {
		t.Fatalf("insert category: %v", err)
	}
	var cardID int
	err = pool.QueryRow(ctx, `
INSERT INTO user_card (
  user_id, film_id, provider, external_id, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, is_planned
) VALUES ($1, $2, 'kinopoisk', $3, $4, 0, 'alone', 'relax', 'relax', $5, TRUE)
RETURNING id`, userID, filmID, strconv.Itoa(kinopoiskID), catID, watchNote).Scan(&cardID)
	if err != nil {
		t.Fatalf("insert planned card: %v", err)
	}
	return cardID
}
