package collections

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
func ListFilms(ctx context.Context, pool *pgxpool.Pool, slug string, cursor *string, limit int, viewerID *uuid.UUID) (FilmsPage, error) {
	if limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}

	var collectionID int
	err := pool.QueryRow(ctx, `
SELECT id FROM collection WHERE slug = $1 AND is_active IS TRUE`, slug).Scan(&collectionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FilmsPage{}, ErrNotFound
		}
		return FilmsPage{}, err
	}

	var totalCount int
	if err := pool.QueryRow(ctx, `
SELECT COUNT(*) FROM collection_film WHERE collection_id = $1`, collectionID).Scan(&totalCount); err != nil {
		return FilmsPage{}, err
	}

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
	if viewerID != nil && len(visible) > 0 {
		filmIDs := make([]int32, len(visible))
		for i, r := range visible {
			filmIDs[i] = int32(r.filmID)
		}
		rrows, err := pool.Query(ctx, `
SELECT film_id, id FROM user_card
WHERE user_id = $1 AND film_id = ANY($2::int[])
  AND is_planned IS FALSE AND rating >= 1.0 AND film_id IS NOT NULL`, *viewerID, filmIDs)
		if err != nil {
			return FilmsPage{}, err
		}
		defer rrows.Close()
		for rrows.Next() {
			var fid, cid int
			if err := rrows.Scan(&fid, &cid); err != nil {
				return FilmsPage{}, err
			}
			rated[fid] = true
			cardByFilm[fid] = cid
		}
	}

	filmIDsForBadges := make([]int32, len(visible))
	for i, r := range visible {
		filmIDsForBadges[i] = int32(r.filmID)
	}
	badgesByFilm, err := loadAwardBadges(ctx, pool, filmIDsForBadges)
	if err != nil {
		return FilmsPage{}, err
	}

	items := make([]FilmItem, 0, len(visible))
	for _, r := range visible {
		var viewerHasRated *bool
		var viewerCardID *int
		if viewerID != nil {
			hr := rated[r.filmID]
			viewerHasRated = &hr
			if cid, ok := cardByFilm[r.filmID]; ok {
				viewerCardID = &cid
			}
		}
		badges := badgesByFilm[r.filmID]
		if badges == nil {
			badges = []FilmAwardBadge{}
		}
		items = append(items, FilmItem{
			FilmID:         r.filmID,
			Title:          r.title,
			Year:           r.year,
			PosterURL:      r.posterURL,
			ViewerHasRated: viewerHasRated,
			ViewerCardID:   viewerCardID,
			AwardBadges:    badges,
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

func loadAwardBadges(ctx context.Context, pool *pgxpool.Pool, filmIDs []int32) (map[int][]FilmAwardBadge, error) {
	if len(filmIDs) == 0 {
		return map[int][]FilmAwardBadge{}, nil
	}
	rows, err := pool.Query(ctx, `
SELECT film_id, kind, ceremony_year FROM film_award_badge
WHERE film_id = ANY($1::int[])
ORDER BY ceremony_year, kind`, filmIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]FilmAwardBadge{}
	for rows.Next() {
		var fid int
		var badge FilmAwardBadge
		if err := rows.Scan(&fid, &badge.Kind, &badge.CeremonyYear); err != nil {
			return nil, err
		}
		out[fid] = append(out[fid], badge)
	}
	return out, rows.Err()
}
