package collections

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListActive returns active global collections with optional viewer progress and pin state.
func ListActive(ctx context.Context, pool *pgxpool.Pool, kind *string, viewerID *uuid.UUID) (ListResponse, error) {
	query := `
SELECT id, slug, kind, title, description, season_year, film_count, content_updated_at,
       cover_url, director_kinopoisk_id
FROM collection
WHERE is_active IS TRUE`
	args := []any{}
	if kind != nil && *kind != "" {
		query += ` AND kind = $1`
		args = append(args, *kind)
	}
	query += ` ORDER BY title ASC, id ASC`

	rows, err := pool.Query(ctx, query, args...)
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
	pinned := map[int]bool{}
	if viewerID != nil {
		prows, err := pool.Query(ctx, `
SELECT collection_id, rated_count, total_count, completed_at
FROM user_collection_progress
WHERE user_id = $1 AND collection_id = ANY($2::int[])`, *viewerID, ids)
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
		pinRows, err := pool.Query(ctx, `
SELECT collection_id FROM user_collection_pin
WHERE user_id = $1 AND collection_id = ANY($2::int[])`, *viewerID, ids)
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
	}

	items := make([]Summary, 0, len(collections))
	for _, c := range collections {
		var progress *UserCollectionProgress
		var isPinnedPtr *bool
		if viewerID != nil {
			ip := pinned[c.id]
			isPinnedPtr = &ip
			if p, ok := progressByID[c.id]; ok {
				progress = &p
			} else {
				progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
			}
		}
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
