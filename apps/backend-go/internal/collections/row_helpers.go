package collections

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type collectionMeta struct {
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

func metaFromActiveRow(r db.ListActiveCollectionsRow) collectionMeta {
	return collectionMeta{
		id:                  int(r.ID),
		slug:                r.Slug,
		kind:                r.Kind,
		title:               r.Title,
		description:         pgconv.TextPtr(r.Description),
		seasonYear:          pgconv.Int4Ptr(r.SeasonYear),
		filmCount:           int(r.FilmCount),
		contentUpdatedAt:    r.ContentUpdatedAt.Time,
		coverURL:            pgconv.TextPtr(r.CoverUrl),
		directorKinopoiskID: pgconv.Int4Ptr(r.DirectorKinopoiskID),
	}
}

func metaFromActiveByKindRow(r db.ListActiveCollectionsByKindRow) collectionMeta {
	return collectionMeta{
		id:                  int(r.ID),
		slug:                r.Slug,
		kind:                r.Kind,
		title:               r.Title,
		description:         pgconv.TextPtr(r.Description),
		seasonYear:          pgconv.Int4Ptr(r.SeasonYear),
		filmCount:           int(r.FilmCount),
		contentUpdatedAt:    r.ContentUpdatedAt.Time,
		coverURL:            pgconv.TextPtr(r.CoverUrl),
		directorKinopoiskID: pgconv.Int4Ptr(r.DirectorKinopoiskID),
	}
}

func metaFromFilmRow(r db.ListCollectionsForFilmRow) collectionMeta {
	return collectionMeta{
		id:                  int(r.ID),
		slug:                r.Slug,
		kind:                r.Kind,
		title:               r.Title,
		description:         pgconv.TextPtr(r.Description),
		seasonYear:          pgconv.Int4Ptr(r.SeasonYear),
		filmCount:           int(r.FilmCount),
		contentUpdatedAt:    r.ContentUpdatedAt.Time,
		coverURL:            pgconv.TextPtr(r.CoverUrl),
		directorKinopoiskID: pgconv.Int4Ptr(r.DirectorKinopoiskID),
	}
}

func metaFromSlugRow(r db.GetActiveCollectionBySlugRow) collectionMeta {
	return collectionMeta{
		id:                  int(r.ID),
		slug:                r.Slug,
		kind:                r.Kind,
		title:               r.Title,
		description:         pgconv.TextPtr(r.Description),
		seasonYear:          pgconv.Int4Ptr(r.SeasonYear),
		filmCount:           int(r.FilmCount),
		contentUpdatedAt:    r.ContentUpdatedAt.Time,
		coverURL:            pgconv.TextPtr(r.CoverUrl),
		directorKinopoiskID: pgconv.Int4Ptr(r.DirectorKinopoiskID),
	}
}

func summaryFromMeta(c collectionMeta, progress *UserCollectionProgress, isPinnedPtr *bool) Summary {
	return Summary{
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
	}
}

func loadViewerExtras(
	ctx context.Context,
	queries *db.Queries,
	userID uuid.UUID,
	ids []int32,
) (progressByID map[int]UserCollectionProgress, pinned map[int]bool, err error) {
	progressByID = map[int]UserCollectionProgress{}
	pinned = map[int]bool{}
	if len(ids) == 0 {
		return progressByID, pinned, nil
	}
	uid := pgconv.UUID(userID)
	prows, err := queries.ListUserCollectionProgressForCollections(ctx, db.ListUserCollectionProgressForCollectionsParams{
		UserID:  uid,
		Column2: ids,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, row := range prows {
		progressByID[int(row.CollectionID)] = UserCollectionProgress{
			RatedCount:  int(row.RatedCount),
			TotalCount:  int(row.TotalCount),
			CompletedAt: pgconv.TimestamptzPtr(row.CompletedAt),
		}
	}
	pinIDs, err := queries.ListPinnedCollectionIDsForUser(ctx, db.ListPinnedCollectionIDsForUserParams{
		UserID:  uid,
		Column2: ids,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, cid := range pinIDs {
		pinned[int(cid)] = true
	}
	return progressByID, pinned, nil
}
