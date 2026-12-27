package collections

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// ListActive returns active global collections with optional viewer progress.
func ListActive(ctx context.Context, queries *db.Queries, kind *string, viewerID *uuid.UUID, includePreviews bool) (ListResponse, error) {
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
	if viewerID != nil {
		var err error
		progressByID, err = loadViewerExtras(ctx, queries, *viewerID, ids)
		if err != nil {
			return ListResponse{}, err
		}
	}

	items := make([]Summary, 0, len(collections))
	for _, c := range collections {
		var progress *UserCollectionProgress
		if viewerID != nil {
			if p, ok := progressByID[c.id]; ok {
				progress = &p
			} else {
				progress = &UserCollectionProgress{RatedCount: 0, TotalCount: c.filmCount}
			}
		}
		sum := summaryFromMeta(c, progress)
		if includePreviews && viewerID != nil {
			preview, err := ListNextUnratedFilms(ctx, queries, c.slug, viewerID, 3)
			if err == nil {
				sum.NextFilmsPreview = preview
			} else if errors.Is(err, ErrNoNextFilm) {
				sum.NextFilmsPreview = []FilmRef{}
			} else if !errors.Is(err, ErrNotFound) {
				return ListResponse{}, err
			}
		}
		items = append(items, sum)
	}
	return ListResponse{Items: items}, nil
}
