package actors

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// FilmItem matches ActorFilmItemResponse.
type FilmItem struct {
	FilmID    int      `json:"film_id"`
	Title     string   `json:"title"`
	Year      *int     `json:"year"`
	PosterURL *string  `json:"poster_url"`
	Genres    []string `json:"genres"`
	Role      *string  `json:"role"`
	MyCardID  *int     `json:"my_card_id"`
	Rating    *float64 `json:"rating"`
	RatedAt   *string  `json:"rated_at"`
}

// FilmsPage matches ActorFilmsPageResponse.
type FilmsPage struct {
	Items      []FilmItem `json:"items"`
	NextCursor *string    `json:"next_cursor"`
}

// ListRatedFilms matches ListActorRatedFilmsService.execute.
func ListRatedFilms(
	ctx context.Context,
	pool *pgxpool.Pool,
	kinopoiskID int,
	cursor string,
	limit int,
	ownerUserID uuid.UUID,
	viewerUserID uuid.UUID,
) (FilmsPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	queries := db.New(pool)
	kpID, err := safeint.Int32FromInt(kinopoiskID)
	if err != nil {
		return FilmsPage{}, err
	}
	personID, err := queries.GetPersonIDByKinopoiskID(ctx, kpID)
	if errors.Is(err, pgx.ErrNoRows) {
		return FilmsPage{}, ErrActorNotFound
	}
	if err != nil {
		return FilmsPage{}, err
	}

	type row struct {
		id      int
		title   string
		year    *int
		poster  *string
		genres  []string
		role    *string
		cardID  int
		rating  *float64
		ratedAt time.Time
	}

	var raw []row
	ownerPg := pgconv.UUID(ownerUserID)
	fetchLimit, err := safeint.Int32FromInt(limit + 1)
	if err != nil {
		return FilmsPage{}, err
	}
	if cursor == "" {
		sqlRows, qerr := queries.ListActorRatedFilmsForUser(ctx, db.ListActorRatedFilmsForUserParams{
			UserID:   ownerPg,
			PersonID: personID,
			Limit:    fetchLimit,
		})
		if qerr != nil {
			return FilmsPage{}, qerr
		}
		raw = make([]row, 0, len(sqlRows))
		for _, r := range sqlRows {
			rv := r.Rating
			raw = append(raw, row{
				id:      int(r.ID),
				title:   r.Title,
				year:    pgconv.Int4Ptr(r.Year),
				poster:  pgconv.TextPtr(r.PosterUrl),
				genres:  filmjson.SliceFromJSON(r.Genres),
				role:    pgconv.TextPtr(r.Role),
				cardID:  int(r.CardID),
				rating:  &rv,
				ratedAt: r.RatedAt.Time,
			})
		}
	} else {
		ratedAt, fid, ok := decodeActorFilmsCursor(cursor)
		if !ok {
			return FilmsPage{}, ErrInvalidCursor
		}
		args := []any{ownerUserID, personID, limit + 1, ratedAt, fid}
		q := fmt.Sprintf(`
SELECT f.id, f.title, f.year, f.poster_url, f.genres, fa.role, uc.id, uc.rating,
       COALESCE(uc.completed_at, uc.created_at)
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id AND fa.person_id = $2
WHERE uc.user_id = $1 AND %s
AND ((COALESCE(uc.completed_at, uc.created_at) < $4)
  OR (COALESCE(uc.completed_at, uc.created_at) = $4 AND f.id < $5))
ORDER BY COALESCE(uc.completed_at, uc.created_at) DESC, f.id DESC
LIMIT $3`, card.RatedCardSQLSuffix)
		rows, qerr := pool.Query(ctx, q, args...)
		if qerr != nil {
			return FilmsPage{}, qerr
		}
		defer rows.Close()
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.title, &r.year, &r.poster, &r.genres, &r.role, &r.cardID, &r.rating, &r.ratedAt); err != nil {
				return FilmsPage{}, err
			}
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
		if _, err := GetSummary(ctx, pool, kinopoiskID, ownerUserID); err != nil {
			return FilmsPage{}, err
		}
	}

	hasMore := len(raw) > limit
	if hasMore {
		raw = raw[:limit]
	}

	myCards := map[int]int{}
	if viewerUserID != ownerUserID && len(raw) > 0 {
		filmIDInts := make([]int, len(raw))
		for i, r := range raw {
			filmIDInts[i] = r.id
		}
		ids, err := safeint.Int32s(filmIDInts)
		if err != nil {
			return FilmsPage{}, err
		}
		mrows, err := queries.ListUserRatedCardsByFilmIDs(ctx, db.ListUserRatedCardsByFilmIDsParams{
			UserID:  pgconv.UUID(viewerUserID),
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
		genres := r.genres
		if genres == nil {
			genres = []string{}
		}
		var roleOut *string
		if r.role != nil {
			s := strings.TrimSpace(*r.role)
			if s != "" {
				roleOut = &s
			}
		}
		var myID *int
		if viewerUserID == ownerUserID {
			cid := r.cardID
			myID = &cid
		} else if cid, ok := myCards[r.id]; ok {
			myID = &cid
		}
		ratedStr := formatRatedAt(r.ratedAt)
		items = append(items, FilmItem{
			FilmID:    r.id,
			Title:     r.title,
			Year:      r.year,
			PosterURL: r.poster,
			Genres:    genres,
			Role:      roleOut,
			MyCardID:  myID,
			Rating:    r.rating,
			RatedAt:   &ratedStr,
		})
	}

	var next *string
	if hasMore && len(raw) > 0 {
		last := raw[len(raw)-1]
		s := encodeActorFilmsCursor(last.ratedAt, last.id)
		next = &s
	}
	if items == nil {
		items = []FilmItem{}
	}
	return FilmsPage{Items: items, NextCursor: next}, nil
}

func encodeActorFilmsCursor(ratedAt time.Time, filmID int) string {
	return formatRatedAt(ratedAt) + ":" + strconv.Itoa(filmID)
}

func decodeActorFilmsCursor(cursor string) (time.Time, int, bool) {
	i := strings.LastIndex(cursor, ":")
	if i <= 0 {
		return time.Time{}, 0, false
	}
	fid, err := strconv.Atoi(cursor[i+1:])
	if err != nil || fid < 1 {
		return time.Time{}, 0, false
	}
	t, err := time.Parse(time.RFC3339Nano, cursor[:i])
	if err != nil {
		t, err = time.Parse(time.RFC3339, cursor[:i])
	}
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05.999999", cursor[:i])
	}
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", cursor[:i])
	}
	if err != nil {
		return time.Time{}, 0, false
	}
	return t, fid, true
}

func formatRatedAt(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.999999")
}
