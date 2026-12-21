package profile

import (
	"context"
	"time"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListPinnedCollections returns pinned collection summaries for a profile.
func ListPinnedCollections(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]collections.Summary, error) {
	ok, err := UserExists(ctx, pool, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	const q = `
SELECT c.slug, c.kind, c.title, c.description, c.season_year, c.film_count, c.content_updated_at,
       c.cover_url, c.director_kinopoisk_id,
       p.rated_count, p.total_count, p.completed_at
FROM user_collection_pin pin
JOIN collection c ON c.id = pin.collection_id
LEFT JOIN user_collection_progress p ON p.collection_id = c.id AND p.user_id = pin.user_id
WHERE pin.user_id = $1 AND c.is_active IS TRUE
ORDER BY pin.sort_order ASC, pin.id ASC`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []collections.Summary
	for rows.Next() {
		var s collections.Summary
		var rc, tc *int
		var completedAt *time.Time
		if err := rows.Scan(
			&s.Slug, &s.Kind, &s.Title, &s.Description, &s.SeasonYear, &s.FilmCount, &s.ContentUpdatedAt,
			&s.CoverURL, &s.DirectorKinopoiskID,
			&rc, &tc, &completedAt,
		); err != nil {
			return nil, err
		}
		if rc != nil && tc != nil {
			s.ViewerProgress = &collections.UserCollectionProgress{RatedCount: *rc, TotalCount: *tc, CompletedAt: completedAt}
		}
		pinned := true
		s.IsPinned = &pinned
		out = append(out, s)
	}
	if out == nil {
		out = []collections.Summary{}
	}
	return out, rows.Err()
}
