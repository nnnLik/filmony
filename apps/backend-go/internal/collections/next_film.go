package collections

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ErrNoNextFilm when there are no unrated films left in the collection.
var ErrNoNextFilm = errors.New("no next film")

// FilmRef is a minimal film pointer for collection previews.
type FilmRef struct {
	FilmID    int     `json:"film_id"`
	Title     string  `json:"title"`
	Year      *int    `json:"year"`
	PosterURL *string `json:"poster_url"`
}

// NextFilmResponse matches GET /api/collections/{slug}/next-film.
type NextFilmResponse struct {
	FilmID         int     `json:"film_id"`
	Title          string  `json:"title"`
	Year           *int    `json:"year"`
	PosterURL      *string `json:"poster_url"`
	CollectionSlug string  `json:"collection_slug"`
	Position       int     `json:"position"`
}

// NextFilmsPage matches GET /api/collections/{slug}/next-films.
type NextFilmsPage struct {
	Items []FilmRef `json:"items"`
}

func viewerUUID(viewerID *uuid.UUID) pgtype.UUID {
	if viewerID == nil {
		return pgconv.UUID(uuid.Nil)
	}
	return pgconv.UUID(*viewerID)
}

func filmRefFromRow(r db.ListNextUnratedFilmsInCollectionRow) FilmRef {
	return FilmRef{
		FilmID: int(r.FilmID), Title: r.Title, Year: pgconv.Int4Ptr(r.Year), PosterURL: pgconv.TextPtr(r.PosterUrl),
	}
}

// ListNextUnratedFilms returns up to limit unrated films in sort_order for the viewer.
func ListNextUnratedFilms(
	ctx context.Context,
	queries *db.Queries,
	slug string,
	viewerID *uuid.UUID,
	limit int,
) ([]FilmRef, error) {
	if limit < 1 {
		limit = 1
	}
	if limit > 25 {
		limit = 25
	}
	limit32, err := safeint.Int32FromInt(limit)
	if err != nil {
		return nil, err
	}
	coll, err := queries.GetActiveCollectionIDBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := queries.ListNextUnratedFilmsInCollection(ctx, db.ListNextUnratedFilmsInCollectionParams{
		CollectionID: coll,
		UserID:       viewerUUID(viewerID),
		Limit:        limit32,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNoNextFilm
	}
	out := make([]FilmRef, 0, len(rows))
	for _, r := range rows {
		out = append(out, filmRefFromRow(r))
	}
	return out, nil
}

// GetNextFilm returns the first unrated film in the collection for the viewer.
func GetNextFilm(ctx context.Context, queries *db.Queries, slug string, viewerID *uuid.UUID) (NextFilmResponse, error) {
	coll, err := queries.GetActiveCollectionIDBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NextFilmResponse{}, ErrNotFound
		}
		return NextFilmResponse{}, err
	}
	rows, err := queries.ListNextUnratedFilmsInCollection(ctx, db.ListNextUnratedFilmsInCollectionParams{
		CollectionID: coll,
		UserID:       viewerUUID(viewerID),
		Limit:        1,
	})
	if err != nil {
		return NextFilmResponse{}, err
	}
	if len(rows) == 0 {
		return NextFilmResponse{}, ErrNoNextFilm
	}
	r := rows[0]
	ref := filmRefFromRow(r)
	return NextFilmResponse{
		FilmID:         ref.FilmID,
		Title:          ref.Title,
		Year:           ref.Year,
		PosterURL:      ref.PosterURL,
		CollectionSlug: slug,
		Position:       int(r.SortOrder),
	}, nil
}
