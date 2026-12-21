package franchises

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
)

// FilmItem matches FranchiseFilmItemResponse (same shape as director catalog films).
type FilmItem struct {
	FilmID             int      `json:"film_id"`
	Title              string   `json:"title"`
	Year               *int     `json:"year"`
	PosterURL          *string  `json:"poster_url"`
	Genres             []string `json:"genres"`
	CommunityAvgRating *float64 `json:"community_avg_rating"`
	RatingsCount       int      `json:"ratings_count"`
	MyCardID           *int     `json:"my_card_id"`
}

// FilmsPage matches FranchiseFilmsPageResponse.
type FilmsPage struct {
	Items      []FilmItem `json:"items"`
	NextCursor *string    `json:"next_cursor"`
}

// ListRatedFilms matches ListFranchiseRatedFilmsService.execute.
func ListRatedFilms(ctx context.Context, pool *pgxpool.Pool, franchiseKey, cursor string, limit int, viewerID *uuid.UUID) (FilmsPage, error) {
	key := strings.TrimSpace(franchiseKey)
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	args := []any{key}
	argn := 2
	cursorSQL := ""
	if cursor != "" {
		rc, fid, ok := decodeFilmsCursor(cursor)
		if !ok {
			return FilmsPage{}, ErrInvalidCursor
		}
		cursorSQL = fmt.Sprintf(` AND ((ratings_count < $%d) OR (ratings_count = $%d AND f.id < $%d))`, argn, argn, argn+1)
		args = append(args, rc, fid)
		argn += 2
	}
	args = append(args, limit+1)

	q := fmt.Sprintf(`
WITH ratings AS (
  SELECT film_id, COUNT(*)::int AS ratings_count
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
)
SELECT f.id, f.title, f.year, f.poster_url, f.genres, r.ratings_count
FROM film f
JOIN ratings r ON r.film_id = f.id
WHERE f.franchise_key = $1%s
ORDER BY r.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $%d`, cursorSQL, argn)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return FilmsPage{}, err
	}
	defer rows.Close()

	type row struct {
		id           int
		title        string
		year         *int
		poster       *string
		genres       []string
		ratingsCount int
	}
	var raw []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.title, &r.year, &r.poster, &r.genres, &r.ratingsCount); err != nil {
			return FilmsPage{}, err
		}
		raw = append(raw, r)
	}
	if err := rows.Err(); err != nil {
		return FilmsPage{}, err
	}

	if len(raw) == 0 && cursor == "" {
		if _, err := GetSummary(ctx, pool, key); err != nil {
			return FilmsPage{}, err
		}
	}

	hasMore := len(raw) > limit
	if hasMore {
		raw = raw[:limit]
	}

	myCards := map[int]int{}
	if viewerID != nil && len(raw) > 0 {
		ids := make([]int32, len(raw))
		for i, r := range raw {
			ids[i] = int32(r.id)
		}
		mrows, err := pool.Query(ctx, `
SELECT film_id, id FROM user_card
WHERE user_id = $1 AND film_id = ANY($2::int[]) AND is_planned IS FALSE AND rating >= 1`,
			*viewerID, ids)
		if err != nil {
			return FilmsPage{}, err
		}
		defer mrows.Close()
		for mrows.Next() {
			var fid, cid int
			if err := mrows.Scan(&fid, &cid); err != nil {
				return FilmsPage{}, err
			}
			myCards[fid] = cid
		}
	}

	items := make([]FilmItem, 0, len(raw))
	for _, r := range raw {
		stats, err := catalog.StatsForFilmID(ctx, pool, r.id)
		if err != nil {
			return FilmsPage{}, err
		}
		var myID *int
		if cid, ok := myCards[r.id]; ok {
			myID = &cid
		}
		genres := r.genres
		if genres == nil {
			genres = []string{}
		}
		items = append(items, FilmItem{
			FilmID:             r.id,
			Title:              r.title,
			Year:               r.year,
			PosterURL:          r.poster,
			Genres:             genres,
			CommunityAvgRating: stats.AvgRating,
			RatingsCount:       stats.RatingsCount,
			MyCardID:           myID,
		})
	}
	var next *string
	if hasMore && len(raw) > 0 {
		last := raw[len(raw)-1]
		s := encodeFilmsCursor(last.ratingsCount, last.id)
		next = &s
	}
	if items == nil {
		items = []FilmItem{}
	}
	return FilmsPage{Items: items, NextCursor: next}, nil
}

func encodeFilmsCursor(ratingsCount, filmID int) string {
	return fmt.Sprintf("%d:%d", ratingsCount, filmID)
}

func decodeFilmsCursor(cursor string) (int, int, bool) {
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	var rc, fid int
	if _, err := fmt.Sscanf(parts[0], "%d", &rc); err != nil || rc < 0 {
		return 0, 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &fid); err != nil || fid < 1 {
		return 0, 0, false
	}
	return rc, fid, true
}
