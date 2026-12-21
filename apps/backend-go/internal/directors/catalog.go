package directors

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
)

var ErrInvalidCursor = errors.New("invalid cursor")

type CatalogItem struct {
	KinopoiskID int    `json:"kinopoisk_id"`
	Name        string `json:"name"`
	FilmsCount  int    `json:"films_count"`
}

type CatalogPage struct {
	Items      []CatalogItem `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

// ListCatalog matches ListDirectorsCatalogService.
func ListCatalog(ctx context.Context, pool *pgxpool.Pool, cursor string, limit int) (CatalogPage, error) {
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	cursorSQL := ""
	args := []any{}
	argn := 1
	if cursor != "" {
		c, kp, ok := decodeDirectorsCursor(cursor)
		if !ok {
			return CatalogPage{}, ErrInvalidCursor
		}
		cursorSQL = fmt.Sprintf(`
AND ((films_count < $%d) OR (films_count = $%d AND kinopoisk_id < $%d))`, argn, argn, argn+1)
		args = append(args, c, kp)
		argn += 2
	}
	args = append(args, limit+1)
	q := fmt.Sprintf(`
SELECT kinopoisk_id, name, films_count FROM (
  SELECT f.primary_director_kinopoisk_id AS kinopoisk_id,
         MAX(f.primary_director_name) AS name,
         COUNT(DISTINCT f.id)::int AS films_count
  FROM film f
  JOIN user_card uc ON uc.film_id = f.id
  WHERE f.primary_director_kinopoisk_id IS NOT NULL AND %s
  GROUP BY f.primary_director_kinopoisk_id
) grouped
WHERE kinopoisk_id IS NOT NULL%s
ORDER BY films_count DESC, kinopoisk_id DESC
LIMIT $%d`, card.RatedCardSQLSuffix, cursorSQL, argn)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return CatalogPage{}, err
	}
	defer rows.Close()

	var items []CatalogItem
	for rows.Next() {
		var kp int64
		var name *string
		var count int
		if err := rows.Scan(&kp, &name, &count); err != nil {
			return CatalogPage{}, err
		}
		n := fmt.Sprintf("Режиссёр #%d", kp)
		if name != nil {
			if s := strings.TrimSpace(*name); s != "" {
				n = s
			}
		}
		items = append(items, CatalogItem{KinopoiskID: int(kp), Name: n, FilmsCount: count})
	}
	if err := rows.Err(); err != nil {
		return CatalogPage{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var next *string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		s := encodeDirectorsCursor(last.FilmsCount, last.KinopoiskID)
		next = &s
	}
	if items == nil {
		items = []CatalogItem{}
	}
	return CatalogPage{Items: items, NextCursor: next}, nil
}

func encodeDirectorsCursor(filmsCount, kinopoiskID int) string {
	return fmt.Sprintf("%d:%d", filmsCount, kinopoiskID)
}

func decodeDirectorsCursor(cursor string) (int, int, bool) {
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	var c, kp int
	if _, err := fmt.Sscanf(parts[0], "%d", &c); err != nil || c < 0 {
		return 0, 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &kp); err != nil || kp < 1 {
		return 0, 0, false
	}
	return c, kp, true
}
