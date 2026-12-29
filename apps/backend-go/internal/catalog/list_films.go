package catalog

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmpalette"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ErrInvalidCursor for bad pagination tokens.
var ErrInvalidCursor = errors.New("invalid cursor")

// FilmsSort matches CatalogFilmsSort.
type FilmsSort string

const (
	FilmsSortPopularity FilmsSort = "popularity"
	FilmsSortAvgRating  FilmsSort = "avg_rating"
)

// FilmsPeriod matches CatalogFilmsPeriod.
type FilmsPeriod string

const (
	FilmsPeriodAllTime FilmsPeriod = "all_time"
	FilmsPeriodMonth   FilmsPeriod = "month"
)

const minRatingsForAvgSort = 3

// FilmListItem matches CatalogFilmItemResponse.
type FilmListItem struct {
	FilmID                 int                     `json:"film_id"`
	Title                  string                  `json:"title"`
	Year                   *int                    `json:"year"`
	PosterURL              *string                 `json:"poster_url"`
	Genres                 []string                `json:"genres"`
	CommunityAvgRating     *float64                `json:"community_avg_rating"`
	RatingsCount           int                     `json:"ratings_count"`
	MyCardID               *int                    `json:"my_card_id"`
	FollowingRatersPreview []FollowingRaterPreview `json:"following_raters_preview,omitempty"`
	PaletteDominant        *string                 `json:"palette_dominant"`
	PaletteAccent          *string                 `json:"palette_accent"`
	PaletteMuted           *string                 `json:"palette_muted"`
}

// FollowingRaterPreview is a compact friend rating for catalog rows.
type FollowingRaterPreview struct {
	UserID   uuid.UUID `json:"user_id"`
	PhotoURL *string   `json:"photo_url"`
	Rating   float64   `json:"rating"`
}

// FilmsListOptions optional catalog filters and enrichments.
type FilmsListOptions struct {
	IncludeFollowingPreview bool
	MinFollowingRating      *int
	InViewerCollections     bool
}

// FilmsPage matches CatalogFilmsPageResponse.
type FilmsPage struct {
	Items      []FilmListItem `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

// ListFilms lists community-rated films for catalog browse.
func ListFilms(
	ctx context.Context,
	pool *pgxpool.Pool,
	cursor string,
	limit int,
	sort FilmsSort,
	period FilmsPeriod,
	q string,
	viewerID *uuid.UUID,
	opts FilmsListOptions,
) (FilmsPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if sort == "" {
		sort = FilmsSortPopularity
	}
	if period == "" {
		period = FilmsPeriodAllTime
	}

	periodFilter := ""
	args := []any{}
	argn := 1
	if period == FilmsPeriodMonth {
		since := time.Now().UTC().Add(-30 * 24 * time.Hour)
		periodFilter = fmt.Sprintf(" AND created_at >= $%d", argn)
		args = append(args, since)
		argn++
	}

	avgMinSQL := ""
	if sort == FilmsSortAvgRating {
		avgMinSQL = fmt.Sprintf(" AND r.ratings_count >= %d", minRatingsForAvgSort)
	}

	titleQ := strings.TrimSpace(q)
	titleSQL := ""
	if titleQ != "" {
		titleSQL = fmt.Sprintf(" AND f.title ILIKE $%d", argn)
		args = append(args, "%"+titleQ+"%")
		argn++
	}

	filterSQL := ""
	if opts.InViewerCollections && viewerID != nil {
		filterSQL += fmt.Sprintf(` AND EXISTS (
  SELECT 1 FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id AND c.is_active IS TRUE
  WHERE cf.film_id = f.id
) AND NOT EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = $%d AND uc.film_id = f.id
    AND uc.is_planned IS FALSE AND uc.rating >= 1
)`, argn)
		args = append(args, *viewerID)
		argn++
	}
	if opts.MinFollowingRating != nil && viewerID != nil {
		filterSQL += fmt.Sprintf(` AND EXISTS (
  SELECT 1 FROM user_card fr
  JOIN user_subscription us ON us.following_user_id = fr.user_id AND us.follower_user_id = $%d
  WHERE fr.film_id = f.id AND fr.is_planned IS FALSE AND fr.rating >= $%d
)`, argn, argn+1)
		args = append(args, *viewerID, *opts.MinFollowingRating)
		argn += 2
	}

	cursorSQL := ""
	if cursor != "" {
		if sort == FilmsSortPopularity {
			rc, fid, ok := decodePopularityCursor(cursor)
			if !ok {
				return FilmsPage{}, ErrInvalidCursor
			}
			cursorSQL = fmt.Sprintf(` AND ((r.ratings_count < $%d) OR (r.ratings_count = $%d AND f.id < $%d))`, argn, argn, argn+1)
			args = append(args, rc, fid)
			argn += 2
		} else {
			avg, fid, ok := decodeAvgRatingCursor(cursor)
			if !ok {
				return FilmsPage{}, ErrInvalidCursor
			}
			cursorSQL = fmt.Sprintf(` AND ((r.community_avg_rating < $%d) OR (r.community_avg_rating = $%d AND f.id < $%d))`, argn, argn, argn+1)
			args = append(args, avg, fid)
			argn += 2
		}
	}

	orderSQL := `ORDER BY r.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC`
	if sort == FilmsSortAvgRating {
		orderSQL = `ORDER BY r.community_avg_rating DESC, f.year DESC NULLS LAST, f.id DESC`
	}

	args = append(args, limit+1)
	limitArg := argn

	query := fmt.Sprintf(`
WITH ratings AS (
  SELECT film_id,
         COUNT(*)::int AS ratings_count,
         ROUND(AVG(rating)::numeric, 1)::float8 AS community_avg_rating
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL%s
  GROUP BY film_id
)
SELECT f.id, f.title, f.year, f.poster_url, f.genres, r.ratings_count, r.community_avg_rating
FROM film f
JOIN ratings r ON r.film_id = f.id
WHERE TRUE%s%s%s%s
%s
LIMIT $%d`, periodFilter, avgMinSQL, titleSQL, filterSQL, cursorSQL, orderSQL, limitArg)

	rows, err := pool.Query(ctx, query, args...)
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
		avg          *float64
	}
	var raw []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.title, &r.year, &r.poster, &r.genres, &r.ratingsCount, &r.avg); err != nil {
			return FilmsPage{}, err
		}
		raw = append(raw, r)
	}
	if err := rows.Err(); err != nil {
		return FilmsPage{}, err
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
		mrows, err := db.New(pool).ListUserRatedCardsByFilmIDs(ctx, db.ListUserRatedCardsByFilmIDsParams{
			UserID:  pgconv.UUID(*viewerID),
			Column2: ids,
		})
		if err != nil {
			return FilmsPage{}, err
		}
		for _, r := range mrows {
			if !r.FilmID.Valid {
				continue
			}
			myCards[int(r.FilmID.Int32)] = int(r.ID)
		}
	}

	items := make([]FilmListItem, 0, len(raw))
	for _, r := range raw {
		var avgRounded *float64
		if r.avg != nil && r.ratingsCount > 0 {
			v := math.Round(*r.avg*10) / 10
			avgRounded = &v
		}
		genres := r.genres
		if genres == nil {
			genres = []string{}
		}
		var myID *int
		if cid, ok := myCards[r.id]; ok {
			myID = &cid
		}
		items = append(items, FilmListItem{
			FilmID:             r.id,
			Title:              r.title,
			Year:               r.year,
			PosterURL:          r.poster,
			Genres:             genres,
			CommunityAvgRating: avgRounded,
			RatingsCount:       r.ratingsCount,
			MyCardID:           myID,
		})
	}

	if len(items) > 0 {
		filmIDs := make([]int, len(items))
		for i, it := range items {
			filmIDs[i] = it.FilmID
		}
		palettes, palErr := filmpalette.LoadByFilmIDs(ctx, db.New(pool), filmIDs)
		if palErr == nil {
			for i := range items {
				pal, ok := palettes[items[i].FilmID]
				if ok {
					items[i].PaletteDominant = pal.Dominant
					items[i].PaletteAccent = pal.Accent
					items[i].PaletteMuted = pal.Muted
					continue
				}
				if items[i].PosterURL != nil {
					filmpalette.EnsureAsync(pool, items[i].FilmID, *items[i].PosterURL)
				}
			}
		}
	}

	if opts.IncludeFollowingPreview && viewerID != nil && len(items) > 0 {
		if err := attachFollowingPreviews(ctx, pool, *viewerID, items); err != nil {
			return FilmsPage{}, err
		}
	}

	var next *string
	if hasMore && len(raw) > 0 {
		last := raw[len(raw)-1]
		var s string
		if sort == FilmsSortPopularity {
			s = encodePopularityCursor(last.ratingsCount, last.id)
		} else {
			avgForCursor := 0.0
			if last.avg != nil {
				avgForCursor = math.Round(*last.avg*10) / 10
			}
			s = encodeAvgRatingCursor(avgForCursor, last.id)
		}
		next = &s
	}
	if items == nil {
		items = []FilmListItem{}
	}
	return FilmsPage{Items: items, NextCursor: next}, nil
}

func encodePopularityCursor(ratingsCount, filmID int) string {
	return fmt.Sprintf("%d:%d", ratingsCount, filmID)
}

func decodePopularityCursor(cursor string) (int, int, bool) {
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

func encodeAvgRatingCursor(avg float64, filmID int) string {
	return fmt.Sprintf("%.1f:%d", avg, filmID)
}

func decodeAvgRatingCursor(cursor string) (float64, int, bool) {
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	var avg float64
	var fid int
	if _, err := fmt.Sscanf(parts[0], "%f", &avg); err != nil {
		return 0, 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &fid); err != nil || fid < 1 {
		return 0, 0, false
	}
	return avg, fid, true
}
