package collections

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ErrNotFound when collection slug is missing or inactive.
var ErrNotFound = errors.New("collection not found")

// GetBySlug returns collection header metadata with optional viewer progress and pin state.
func GetBySlug(ctx context.Context, queries *db.Queries, slug string, viewerID *uuid.UUID) (Summary, error) {
	row, err := queries.GetActiveCollectionBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Summary{}, ErrNotFound
		}
		return Summary{}, err
	}
	c := metaFromSlugRow(row)

	var progress *UserCollectionProgress
	var isPinnedPtr *bool
	if viewerID != nil {
		uid := pgconv.UUID(*viewerID)
		p, err := queries.GetUserCollectionProgressByUserAndCollection(ctx, db.GetUserCollectionProgressByUserAndCollectionParams{
			UserID:       uid,
			CollectionID: int32(c.id),
		})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Summary{}, err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
		} else {
			progress = &UserCollectionProgress{
				RatedCount:  int(p.RatedCount),
				TotalCount:  int(p.TotalCount),
				CompletedAt: pgconv.TimestamptzPtr(p.CompletedAt),
			}
		}
		_, err = queries.GetUserCollectionPinIDByUserAndCollection(ctx, db.GetUserCollectionPinIDByUserAndCollectionParams{
			UserID:       uid,
			CollectionID: int32(c.id),
		})
		isPinned := err == nil
		isPinnedPtr = &isPinned
	}

	return summaryFromMeta(c, progress, isPinnedPtr), nil
}
