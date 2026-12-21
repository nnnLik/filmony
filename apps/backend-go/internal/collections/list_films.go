package collections

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ErrInvalidCursor when collection films cursor cannot be parsed.
var ErrInvalidCursor = errors.New("invalid cursor")

func encodeCursor(sortOrder, filmID int) string {
	return fmt.Sprintf("%d:%d", sortOrder, filmID)
}

func decodeCursor(cursor string) (sortOrder, filmID int, ok bool) {
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	so, err := strconv.Atoi(parts[0])
	if err != nil || so < 0 {
		return 0, 0, false
	}
	fid, err := strconv.Atoi(parts[1])
	if err != nil || fid < 1 {
		return 0, 0, false
	}
	return so, fid, true
}

// ListFilms paginates collection films by sort_order with optional viewer rated flags.
func ListFilms(ctx context.Context, queries *db.Queries, pool *pgxpool.Pool, slug string, cursor *string, limit int, viewerID *uuid.UUID) (FilmsPage, error) {
	if limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}

	collectionID64, err := queries.GetActiveCollectionIDBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FilmsPage{}, ErrNotFound
		}
		return FilmsPage{}, err
	}
	collectionID := int(collectionID64)

	totalCount64, err := queries.CountCollectionFilmsByCollectionID(ctx, int32(collectionID))
	if err != nil {
		return FilmsPage{}, err
	}
	totalCount := int(totalCount64)

	query := `
SELECT cf.sort_order, f.id, f.title, f.year, f.poster_url
FROM collection_film cf
JOIN film f ON f.id = cf.film_id
WHERE cf.collection_id = $1`
	args := []any{collectionID}
	argN := 2
	if cursor != nil && *cursor != "" {
		sortOrder, filmID, ok := decodeCursor(*cursor)
		if !ok {
			return FilmsPage{}, ErrInvalidCursor
		}
		query += fmt.Sprintf(` AND (cf.sort_order > $%d OR (cf.sort_order = $%d AND cf.film_id > $%d))`, argN, argN, argN+1)
		args = append(args, sortOrder, filmID)
		argN += 2
	}
	query += fmt.Sprintf(` ORDER BY cf.sort_order ASC, cf.film_id ASC LIMIT $%d`, argN)
	args = append(args, limit+1)

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return FilmsPage{}, err
	}
	defer rows.Close()

	type row struct {
		sortOrder int
		filmID    int
		title     string
		year      *int
		posterURL *string
	}
	var visible []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.sortOrder, &r.filmID, &r.title, &r.year, &r.posterURL); err != nil {
			return FilmsPage{}, err
		}
		visible = append(visible, r)
	}
	if err := rows.Err(); err != nil {
		return FilmsPage{}, err
	}

	hasMore := len(visible) > limit
	if hasMore {
		visible = visible[:limit]
	}

	rated := map[int]bool{}
	cardByFilm := map[int]int{}
	viewerRatingByFilm := map[int]float64{}
	filmIDsForBadges := make([]int32, len(visible))
	for i, r := range visible {
		filmIDsForBadges[i] = int32(r.filmID)
	}
	if viewerID != nil && len(visible) > 0 {
		rrows, err := queries.ListViewerRatedCardsForFilms(ctx, db.ListViewerRatedCardsForFilmsParams{
			UserID:  pgconv.UUID(*viewerID),
			Column2: filmIDsForBadges,
		})
		if err != nil {
			return FilmsPage{}, err
		}
		for _, row := range rrows {
			if !row.FilmID.Valid {
				continue
			}
			fid := int(row.FilmID.Int32)
			rated[fid] = true
			cardByFilm[fid] = int(row.ID)
			viewerRatingByFilm[fid] = row.Rating
		}
	}

	communityByFilm := map[int]struct {
		avg   *float64
		count int
	}{}
	if len(visible) > 0 {
		crows, err := queries.ListCommunityFilmRatingStats(ctx, filmIDsForBadges)
		if err != nil {
			return FilmsPage{}, err
		}
		for _, row := range crows {
			if !row.FilmID.Valid {
				continue
			}
			fid := int(row.FilmID.Int32)
			var rounded *float64
			if row.Count > 0 {
				r := math.Round(row.Avg*10) / 10
				rounded = &r
			}
			communityByFilm[fid] = struct {
				avg   *float64
				count int
			}{avg: rounded, count: int(row.Count)}
		}
	}
	badgesByFilm, err := loadAwardBadges(ctx, queries, filmIDsForBadges)
	if err != nil {
		return FilmsPage{}, err
	}

	items := make([]FilmItem, 0, len(visible))
	for _, r := range visible {
		var viewerHasRated *bool
		var viewerCardID *int
		var viewerRating *float64
		if viewerID != nil {
			hr := rated[r.filmID]
			viewerHasRated = &hr
			if cid, ok := cardByFilm[r.filmID]; ok {
				viewerCardID = &cid
			}
			if vr, ok := viewerRatingByFilm[r.filmID]; ok {
				viewerRating = &vr
			}
		}
		comm := communityByFilm[r.filmID]
		badges := badgesByFilm[r.filmID]
		if badges == nil {
			badges = []FilmAwardBadge{}
		}
		items = append(items, FilmItem{
			FilmID:             r.filmID,
			Title:              r.title,
			Year:               r.year,
			PosterURL:          r.posterURL,
			ViewerHasRated:     viewerHasRated,
			ViewerCardID:       viewerCardID,
			ViewerRating:       viewerRating,
			CommunityAvgRating: comm.avg,
			RatingsCount:       comm.count,
			AwardBadges:        badges,
		})
	}

	var nextCursor *string
	if hasMore && len(visible) > 0 {
		last := visible[len(visible)-1]
		encoded := encodeCursor(last.sortOrder, last.filmID)
		nextCursor = &encoded
	}

	return FilmsPage{Items: items, NextCursor: nextCursor, TotalCount: totalCount}, nil
}

func loadAwardBadges(ctx context.Context, queries *db.Queries, filmIDs []int32) (map[int][]FilmAwardBadge, error) {
	if len(filmIDs) == 0 {
		return map[int][]FilmAwardBadge{}, nil
	}
	rows, err := queries.ListFilmAwardBadgesByFilmIDs(ctx, filmIDs)
	if err != nil {
		return nil, err
	}
	out := map[int][]FilmAwardBadge{}
	for _, row := range rows {
		fid := int(row.FilmID)
		out[fid] = append(out[fid], FilmAwardBadge{
			Kind:         row.Kind,
			CeremonyYear: int(row.CeremonyYear),
		})
	}
	return out, nil
}
