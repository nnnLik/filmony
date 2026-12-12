package films

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserCollectionProgress matches UserCollectionProgressResponse.
type UserCollectionProgress struct {
	RatedCount  int        `json:"rated_count"`
	TotalCount  int        `json:"total_count"`
	CompletedAt *time.Time `json:"completed_at"`
}

// CollectionSummary matches CollectionSummaryResponse.
type CollectionSummary struct {
	Slug            string                  `json:"slug"`
	Kind            string                  `json:"kind"`
	Title           string                  `json:"title"`
	Description     *string                 `json:"description"`
	SeasonYear      *int                    `json:"season_year"`
	FilmCount       int                     `json:"film_count"`
	ContentUpdatedAt time.Time              `json:"content_updated_at"`
	ViewerProgress  *UserCollectionProgress `json:"viewer_progress"`
	IsPinned        *bool                   `json:"is_pinned"`
}

// CollectionList matches CollectionListResponse.
type CollectionList struct {
	Items []CollectionSummary `json:"items"`
}

// ListCollectionsForFilm returns active collections containing the film.
func ListCollectionsForFilm(ctx context.Context, pool *pgxpool.Pool, filmID int, viewerID uuid.UUID) (CollectionList, error) {
	rows, err := pool.Query(ctx, `
SELECT c.id, c.slug, c.kind, c.title, c.description, c.season_year, c.film_count, c.content_updated_at
FROM collection c
JOIN collection_film cf ON cf.collection_id = c.id
WHERE cf.film_id = $1 AND c.is_active IS TRUE
ORDER BY c.title ASC, c.id ASC`, filmID)
	if err != nil {
		return CollectionList{}, err
	}
	defer rows.Close()

	type collRow struct {
		id               int
		slug             string
		kind             string
		title            string
		description      *string
		seasonYear       *int
		filmCount        int
		contentUpdatedAt time.Time
	}
	var collections []collRow
	for rows.Next() {
		var c collRow
		if err := rows.Scan(&c.id, &c.slug, &c.kind, &c.title, &c.description, &c.seasonYear, &c.filmCount, &c.contentUpdatedAt); err != nil {
			return CollectionList{}, err
		}
		collections = append(collections, c)
	}
	if err := rows.Err(); err != nil {
		return CollectionList{}, err
	}
	if len(collections) == 0 {
		return CollectionList{Items: []CollectionSummary{}}, nil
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
		return CollectionList{}, err
	}
	defer prows.Close()
	for prows.Next() {
		var cid int
		var p UserCollectionProgress
		if err := prows.Scan(&cid, &p.RatedCount, &p.TotalCount, &p.CompletedAt); err != nil {
			return CollectionList{}, err
		}
		progressByID[cid] = p
	}

	pinned := map[int]bool{}
	pinRows, err := pool.Query(ctx, `
SELECT collection_id FROM user_collection_pin
WHERE user_id = $1 AND collection_id = ANY($2::int[])`, viewerID, ids)
	if err != nil {
		return CollectionList{}, err
	}
	defer pinRows.Close()
	for pinRows.Next() {
		var cid int
		if err := pinRows.Scan(&cid); err != nil {
			return CollectionList{}, err
		}
		pinned[cid] = true
	}

	items := make([]CollectionSummary, 0, len(collections))
	for _, c := range collections {
		var progress *UserCollectionProgress
		isPinned := pinned[c.id]
		isPinnedPtr := &isPinned
		if p, ok := progressByID[c.id]; ok {
			progress = &p
		} else {
			progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
		}
		items = append(items, CollectionSummary{
			Slug:             c.slug,
			Kind:             c.kind,
			Title:            c.title,
			Description:      c.description,
			SeasonYear:       c.seasonYear,
			FilmCount:        c.filmCount,
			ContentUpdatedAt: c.contentUpdatedAt,
			ViewerProgress:   progress,
			IsPinned:         isPinnedPtr,
		})
	}
	return CollectionList{Items: items}, nil
}