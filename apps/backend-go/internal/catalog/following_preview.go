package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

const maxFollowingPreviewPerFilm = 3

func attachFollowingPreviews(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []FilmListItem) error {
	ids := make([]int32, len(items))
	idxByFilm := make(map[int]int, len(items))
	for i, it := range items {
		ids[i] = int32(it.FilmID)
		idxByFilm[it.FilmID] = i
	}
	rows, err := db.New(pool).ListFollowingRatersPreviewByFilmIDs(ctx, db.ListFollowingRatersPreviewByFilmIDsParams{
		FollowerUserID: pgconv.UUID(viewerID),
		Column2:        ids,
	})
	if err != nil {
		return err
	}
	perFilm := map[int]int{}
	for _, row := range rows {
		if !row.FilmID.Valid {
			continue
		}
		fid := int(row.FilmID.Int32)
		if perFilm[fid] >= maxFollowingPreviewPerFilm {
			continue
		}
		perFilm[fid]++
		idx := idxByFilm[fid]
		items[idx].FollowingRatersPreview = append(items[idx].FollowingRatersPreview, FollowingRaterPreview{
			UserID:   pgconv.FromUUID(row.UserID),
			PhotoURL: pgconv.TextPtr(row.PhotoUrl),
			Rating:   row.Rating,
		})
	}
	return nil
}
