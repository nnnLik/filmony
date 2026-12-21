package films

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/collections"
)

// Re-export collection summary types for film handlers.
type (
	UserCollectionProgress = collections.UserCollectionProgress
	CollectionSummary      = collections.Summary
	CollectionList         = collections.ListResponse
)

// ListCollectionsForFilm returns active collections containing the film.
func ListCollectionsForFilm(ctx context.Context, pool *pgxpool.Pool, filmID int, viewerID uuid.UUID) (CollectionList, error) {
	return collections.ListForFilm(ctx, pool, filmID, viewerID)
}
