package collections

import (
	"context"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// ListForFilm returns active collections containing the film (viewer always authenticated).
func ListForFilm(ctx context.Context, queries *db.Queries, filmID int, viewerID uuid.UUID) (ListResponse, error) {
	rows, err := queries.ListCollectionsForFilm(ctx, int32(filmID))
	if err != nil {
		return ListResponse{}, err
	}
	var collections []collectionMeta
	for _, r := range rows {
		collections = append(collections, metaFromFilmRow(r))
	}
	if len(collections) == 0 {
		return ListResponse{Items: []Summary{}}, nil
	}

	ids := make([]int32, len(collections))
	for i, c := range collections {
		ids[i] = int32(c.id)
	}

	progressByID, pinned, err := loadViewerExtras(ctx, queries, viewerID, ids)
	if err != nil {
		return ListResponse{}, err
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
		items = append(items, summaryFromMeta(c, progress, isPinnedPtr))
	}
	return ListResponse{Items: items}, nil
}
