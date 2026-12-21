package collections

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound when collection slug is missing or inactive.
var ErrNotFound = errors.New("collection not found")

// GetBySlug returns collection header metadata with optional viewer progress and pin state.
func GetBySlug(ctx context.Context, pool *pgxpool.Pool, slug string, viewerID *uuid.UUID) (Summary, error) {
	var c struct {
		id                  int
		slug                string
		kind                string
		title               string
		description         *string
		seasonYear          *int
		filmCount           int
		contentUpdatedAt    time.Time
		coverURL            *string
		directorKinopoiskID *int
	}
	err := pool.QueryRow(ctx, `
SELECT id, slug, kind, title, description, season_year, film_count, content_updated_at,
       cover_url, director_kinopoisk_id
FROM collection
WHERE slug = $1 AND is_active IS TRUE`, slug).Scan(
		&c.id, &c.slug, &c.kind, &c.title, &c.description, &c.seasonYear, &c.filmCount, &c.contentUpdatedAt,
		&c.coverURL, &c.directorKinopoiskID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Summary{}, ErrNotFound
		}
		return Summary{}, err
	}

	var progress *UserCollectionProgress
	var isPinnedPtr *bool
	if viewerID != nil {
		var p UserCollectionProgress
		err = pool.QueryRow(ctx, `
SELECT rated_count, total_count, completed_at
FROM user_collection_progress
WHERE user_id = $1 AND collection_id = $2`, *viewerID, c.id).Scan(&p.RatedCount, &p.TotalCount, &p.CompletedAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Summary{}, err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
		} else {
			progress = &p
		}
		var pinID int
		err = pool.QueryRow(ctx, `
SELECT id FROM user_collection_pin WHERE user_id = $1 AND collection_id = $2`, *viewerID, c.id).Scan(&pinID)
		isPinned := err == nil
		isPinnedPtr = &isPinned
	}

	return Summary{
		Slug:                c.slug,
		Kind:                c.kind,
		Title:               c.title,
		Description:         c.description,
		SeasonYear:          c.seasonYear,
		FilmCount:           c.filmCount,
		ContentUpdatedAt:    c.contentUpdatedAt,
		CoverURL:            c.coverURL,
		DirectorKinopoiskID: c.directorKinopoiskID,
		ViewerProgress:      progress,
		IsPinned:            isPinnedPtr,
	}, nil
}
