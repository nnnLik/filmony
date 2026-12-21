package support

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedPerson inserts a person row and returns internal person id + kinopoisk id.
func SeedPerson(t *testing.T, pool *pgxpool.Pool, kinopoiskID int, name, posterURL string) int {
	t.Helper()
	ctx := context.Background()
	var personID int
	err := pool.QueryRow(ctx, `
INSERT INTO person (kinopoisk_id, name, poster_url)
VALUES ($1, $2, $3)
RETURNING id`, kinopoiskID, name, posterURL).Scan(&personID)
	if err != nil {
		t.Fatalf("insert person: %v", err)
	}
	return personID
}

// SeedFilmActor links a film to a person in cast.
func SeedFilmActor(t *testing.T, pool *pgxpool.Pool, filmID, personID int, role string) {
	t.Helper()
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
INSERT INTO film_actor (film_id, person_id, billing_order, role)
VALUES ($1, $2, 1, $3)`, filmID, personID, role)
	if err != nil {
		t.Fatalf("insert film_actor: %v", err)
	}
}
