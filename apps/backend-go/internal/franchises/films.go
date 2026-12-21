package franchises

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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

	type row struct {
		id           int
		title        string
		year         *int
		poster       *string
		genres       []string
		ratingsCount int
	}

	var raw []row
	queries := db.New(pool)
	keyPg := pgtype.Text{String: key, Valid: true}
	if cursor == "" {
		sqlRows, err := queries.ListFranchiseRatedFilms(ctx, db.ListFranchiseRatedFilmsParams{
			FranchiseKey: keyPg,
			Limit:        int32(limit + 1),
		})
		if err != nil {
			return FilmsPage{}, err
		}
		raw = make([]row, 0, len(sqlRows))
		for _, r := range sqlRows {
			raw = append(raw, row{
				id:           int(r.ID),
				title:        r.Title,
				year:         pgconv.Int4Ptr(r.Year),
				poster:       pgconv.TextPtr(r.PosterUrl),
				genres:       filmjson.SliceFromJSON(r.Genres),
				ratingsCount: int(r.RatingsCount),
			})
		}
	} else {
		rc, fid, ok := decodeFilmsCursor(cursor)
		if !ok {
			return FilmsPage{}, ErrInvalidCursor
		}
		const q = `
WITH ratings AS (
  SELECT film_id, COUNT(*)::int AS ratings_count
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
)
SELECT f.id, f.title, f.year, f.poster_url, f.genres, r.ratings_count
FROM film f
JOIN ratings r ON r.film_id = f.id
WHERE f.franchise_key = $1
  AND ((r.ratings_count < $2) OR (r.ratings_count = $2 AND f.id < $3))
ORDER BY r.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $4`
		rows, err := pool.Query(ctx, q, key, rc, fid, limit+1)
		if err != nil {
			return FilmsPage{}, err
		}
		defer rows.Close()
		for rows.Next() {
			var r row
			var genres []string
			if err := rows.Scan(&r.id, &r.title, &r.year, &r.poster, &genres, &r.ratingsCount); err != nil {
				return FilmsPage{}, err
			}
			r.genres = genres
			if r.genres == nil {
				r.genres = []string{}
			}
			raw = append(raw, r)
		}
		if err := rows.Err(); err != nil {
			return FilmsPage{}, err
		}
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
		mrows, err := queries.ListUserRatedCardsByFilmIDs(ctx, db.ListUserRatedCardsByFilmIDsParams{
			UserID:  pgconv.UUID(*viewerID),
			Column2: ids,
		})
		if err != nil {
			return FilmsPage{}, err
		}
		for _, mr := range mrows {
			myCards[int(mr.FilmID.Int32)] = int(mr.ID)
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
