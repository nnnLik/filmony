package collections

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListForFilm returns active collections containing the film (viewer always authenticated).
func ListForFilm(ctx context.Context, pool *pgxpool.Pool, filmID int, viewerID uuid.UUID) (ListResponse, error) {
	rows, err := pool.Query(ctx, `
SELECT c.id, c.slug, c.kind, c.title, c.description, c.season_year, c.film_count, c.content_updated_at,
       c.cover_url, c.director_kinopoisk_id
FROM collection c
JOIN collection_film cf ON cf.collection_id = c.id
WHERE cf.film_id = $1 AND c.is_active IS TRUE
ORDER BY c.title ASC, c.id ASC`, filmID)
	if err != nil {
		return ListResponse{}, err
	}
	defer rows.Close()

	type collRow struct {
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
	var collections []collRow
	for rows.Next() {
		var c collRow
		if err := rows.Scan(&c.id, &c.slug, &c.kind, &c.title, &c.description, &c.seasonYear, &c.filmCount, &c.contentUpdatedAt, &c.coverURL, &c.directorKinopoiskID); err != nil {
			return ListResponse{}, err
		}
		collections = append(collections, c)
	}
	if err := rows.Err(); err != nil {
		return ListResponse{}, err
	}
	if len(collections) == 0 {
		return ListResponse{Items: []Summary{}}, nil
	}

	ids := make([]int32, len(collections))
	for i, c := range collections {
		ids[i] = int32(c.id)
	}

	progressByID := map[int]UserCollectionProgress{}
	prows, err := pool.Query(ctx, `
SELECT collection_id, rated_count, total_count, completed_at
FROM user_collection_progress
WHERE user_id = $1 AND collection_id = ANY($2::int[])`, viewerID, ids)
	if err != nil {
		return ListResponse{}, err
	}
	defer prows.Close()
	for prows.Next() {
		var cid int
		var p UserCollectionProgress
		if err := prows.Scan(&cid, &p.RatedCount, &p.TotalCount, &p.CompletedAt); err != nil {
			return ListResponse{}, err
		}
		progressByID[cid] = p
	}

	pinned := map[int]bool{}
	pinRows, err := pool.Query(ctx, `
SELECT collection_id FROM user_collection_pin
WHERE user_id = $1 AND collection_id = ANY($2::int[])`, viewerID, ids)
	if err != nil {
		return ListResponse{}, err
	}
	defer pinRows.Close()
	for pinRows.Next() {
		var cid int
		if err := pinRows.Scan(&cid); err != nil {
			return ListResponse{}, err
		}
		pinned[cid] = true
	}

	items := make([]Summary, 0, len(collections))
	for _, c := range collections {
		var progress *UserCollectionProgress
		if p, ok := progressByID[c.id]; ok {
			progress = &p
		} else {
			progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
		}
		isPinned := pinned[c.id]
		isPinnedPtr := &isPinned
		items = append(items, Summary{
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
		})
	}
	return ListResponse{Items: items}, nil
}
