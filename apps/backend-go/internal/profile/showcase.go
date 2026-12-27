package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ErrInvalidShowcase when showcase_film_ids length or cards are invalid.
var ErrInvalidShowcase = errors.New("invalid showcase")

// ShowcaseFilm is a public showcase entry with poster metadata.
type ShowcaseFilm struct {
	FilmID    int     `json:"film_id"`
	Title     string  `json:"title"`
	Year      *int    `json:"year"`
	PosterURL *string `json:"poster_url"`
}

// ListShowcaseFilmIDs loads ordered showcase film ids for GET /api/me/profile.
func ListShowcaseFilmIDs(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]int, error) {
	rows, err := db.New(pool).ListProfileShowcaseFilmIDs(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []int{}, nil
	}
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = int(r)
	}
	return out, nil
}

// ListShowcaseFilms loads showcase films for a public profile.
func ListShowcaseFilms(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]ShowcaseFilm, error) {
	rows, err := db.New(pool).ListShowcaseFilmsByUserID(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]ShowcaseFilm, 0, len(rows))
	for _, r := range rows {
		out = append(out, ShowcaseFilm{
			FilmID: int(r.ID), Title: r.Title, Year: pgconv.Int4Ptr(r.Year), PosterURL: pgconv.TextPtr(r.PosterUrl),
		})
	}
	return out, nil
}

// ReplaceShowcase validates and replaces the viewer profile showcase (0 or 3 films).
func ReplaceShowcase(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, filmIDs []int) error {
	if len(filmIDs) != 0 && len(filmIDs) != 3 {
		return ErrInvalidShowcase
	}
	queries := db.New(pool)
	if len(filmIDs) == 0 {
		return queries.DeleteProfileShowcaseForUser(ctx, pgconv.UUID(userID))
	}
	id32, err := safeint.Int32s(filmIDs)
	if err != nil {
		return ErrInvalidShowcase
	}
	for _, fid := range filmIDs {
		exists, err := queries.FilmExistsByID(ctx, int32(fid))
		if err != nil {
			return err
		}
		if !exists {
			return ErrInvalidShowcase
		}
	}
	count, err := queries.CountViewerRatedFilmsAmongIDs(ctx, db.CountViewerRatedFilmsAmongIDsParams{
		UserID:  pgconv.UUID(userID),
		Column2: id32,
	})
	if err != nil {
		return err
	}
	if count != 3 {
		return ErrInvalidShowcase
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(pool).WithTx(tx)
	if err := q.DeleteProfileShowcaseForUser(ctx, pgconv.UUID(userID)); err != nil {
		return err
	}
	for i, fid := range filmIDs {
		if err := q.InsertProfileShowcaseFilm(ctx, db.InsertProfileShowcaseFilmParams{
			UserID: pgconv.UUID(userID), FilmID: int32(fid), SortOrder: int32(i),
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
