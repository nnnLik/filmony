package collections

import (
	"context"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// ListActive returns active global collections with optional viewer progress and pin state.
func ListActive(ctx context.Context, queries *db.Queries, kind *string, viewerID *uuid.UUID) (ListResponse, error) {
	var collections []collectionMeta
	if kind != nil && *kind != "" {
		rows, err := queries.ListActiveCollectionsByKind(ctx, *kind)
		if err != nil {
			return ListResponse{}, err
		}
		for _, r := range rows {
			collections = append(collections, metaFromActiveByKindRow(r))
		}
	} else {
		rows, err := queries.ListActiveCollections(ctx)
		if err != nil {
			return ListResponse{}, err
		}
		for _, r := range rows {
			collections = append(collections, metaFromActiveRow(r))
		}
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
		var err error
		progressByID, pinned, err = loadViewerExtras(ctx, queries, *viewerID, ids)
		if err != nil {
			return ListResponse{}, err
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
		items = append(items, summaryFromMeta(c, progress, isPinnedPtr))
	}
	return ListResponse{Items: items}, nil
}
