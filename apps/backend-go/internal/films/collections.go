package films

import (
	"context"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// Re-export collection summary types for film handlers.
type (
	UserCollectionProgress = collections.UserCollectionProgress
	CollectionSummary      = collections.Summary
	CollectionList         = collections.ListResponse
)

// ListCollectionsForFilm returns active collections containing the film.
func ListCollectionsForFilm(ctx context.Context, queries *db.Queries, filmID int, viewerID uuid.UUID) (CollectionList, error) {
	return collections.ListForFilm(ctx, queries, filmID, viewerID)
}
