package actors

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	queries := db.New(pool)
	kpID, err := safeint.Int32FromInt(kinopoiskID)
	if err != nil {
		return Summary{}, err
	}
	person, err := queries.GetPersonByKinopoiskID(ctx, kpID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Summary{}, ErrActorNotFound
	}
	if err != nil {
		return Summary{}, err
	}

	filmsCount, err := queries.CountActorRatedFilmsForUser(ctx, db.CountActorRatedFilmsForUserParams{
		UserID:   pgconv.UUID(ownerUserID),
		PersonID: person.ID,
	})
	if err != nil {
		return Summary{}, err
	}
	if filmsCount == 0 {
		return Summary{}, ErrActorNotFound
	}

	return Summary{
		KinopoiskID: kinopoiskID,
		Name:        person.Name,
		PosterURL:   pgconv.TextPtr(person.PosterUrl),
		FilmsCount:  int(filmsCount),
	}, nil
}
