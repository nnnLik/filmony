package actors

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
)

var ErrActorNotFound = errors.New("actor not found")
var ErrInvalidCursor = errors.New("invalid cursor")

// Summary matches ActorSummaryResponse.
type Summary struct {
	KinopoiskID int     `json:"kinopoisk_id"`
	Name        string  `json:"name"`
	PosterURL   *string `json:"poster_url"`
	FilmsCount  int     `json:"films_count"`
}

// GetSummary matches GetActorSummaryService.execute.
func GetSummary(ctx context.Context, pool *pgxpool.Pool, kinopoiskID int, ownerUserID uuid.UUID) (Summary, error) {
	var personID int
	var name string
	var poster *string
	err := pool.QueryRow(ctx, `
SELECT id, name, poster_url FROM person WHERE kinopoisk_id = $1`, kinopoiskID).Scan(&personID, &name, &poster)
	if errors.Is(err, pgx.ErrNoRows) {
		return Summary{}, ErrActorNotFound
	}
	if err != nil {
		return Summary{}, err
	}

	var filmsCount int
	err = pool.QueryRow(ctx, `
SELECT COUNT(DISTINCT uc.film_id)::int
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id
WHERE uc.user_id = $1 AND fa.person_id = $2 AND `+card.RatedCardSQLSuffix,
		ownerUserID, personID).Scan(&filmsCount)
	if err != nil {
		return Summary{}, err
	}
	if filmsCount == 0 {
		return Summary{}, ErrActorNotFound
	}

	var posterOut *string
	if poster != nil {
		posterOut = poster
	}

	return Summary{
		KinopoiskID: kinopoiskID,
		Name:        name,
		PosterURL:   posterOut,
		FilmsCount:  filmsCount,
	}, nil
}
