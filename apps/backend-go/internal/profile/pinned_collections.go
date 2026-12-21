package profile

import (
	"context"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	rows, err := db.New(pool).ListPinnedCollectionsForUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	var out []collections.Summary
	for _, row := range rows {
		var s collections.Summary
		s.Slug = row.Slug
		s.Kind = row.Kind
		s.Title = row.Title
		s.Description = pgconv.TextPtr(row.Description)
		s.SeasonYear = pgconv.Int4Ptr(row.SeasonYear)
		s.FilmCount = int(row.FilmCount)
		if row.ContentUpdatedAt.Valid {
			t := row.ContentUpdatedAt.Time
			s.ContentUpdatedAt = t
		}
		s.CoverURL = pgconv.TextPtr(row.CoverUrl)
		s.DirectorKinopoiskID = pgconv.Int4Ptr(row.DirectorKinopoiskID)
		rc := pgconv.Int4Ptr(row.RatedCount)
		tc := pgconv.Int4Ptr(row.TotalCount)
		completedAt := pgconv.TimestamptzPtr(row.CompletedAt)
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
	return out, nil
}
