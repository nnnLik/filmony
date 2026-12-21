package directors

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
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

	var items []CatalogItem
	queries := db.New(pool)
	if cursor == "" {
		sqlRows, err := queries.ListDirectorsCatalog(ctx, int32(limit+1))
		if err != nil {
			return CatalogPage{}, err
		}
		items = make([]CatalogItem, 0, len(sqlRows))
		for _, r := range sqlRows {
			if !r.KinopoiskID.Valid {
				continue
			}
			items = append(items, CatalogItem{
				KinopoiskID: int(r.KinopoiskID.Int32),
				Name:        directorCatalogName(r.KinopoiskID.Int32, r.Name),
				FilmsCount:  int(r.FilmsCount),
			})
		}
	} else {
		c, kp, ok := decodeDirectorsCursor(cursor)
		if !ok {
			return CatalogPage{}, ErrInvalidCursor
		}
		args := []any{c, kp, limit + 1}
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
WHERE kinopoisk_id IS NOT NULL
AND ((films_count < $1) OR (films_count = $1 AND kinopoisk_id < $2))
ORDER BY films_count DESC, kinopoisk_id DESC
LIMIT $3`, card.RatedCardSQLSuffix)
		rows, err := pool.Query(ctx, q, args...)
		if err != nil {
			return CatalogPage{}, err
		}
		defer rows.Close()
		for rows.Next() {
			var kpID int64
			var name *string
			var count int
			if err := rows.Scan(&kpID, &name, &count); err != nil {
				return CatalogPage{}, err
			}
			n := fmt.Sprintf("Режиссёр #%d", kpID)
			if name != nil {
				if s := strings.TrimSpace(*name); s != "" {
					n = s
				}
			}
			items = append(items, CatalogItem{KinopoiskID: int(kpID), Name: n, FilmsCount: count})
		}
		if err := rows.Err(); err != nil {
			return CatalogPage{}, err
		}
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

func directorCatalogName(kp int32, nameVal interface{}) string {
	fallback := fmt.Sprintf("Режиссёр #%d", kp)
	if nameVal == nil {
		return fallback
	}
	var s string
	switch v := nameVal.(type) {
	case string:
		s = v
	case *string:
		if v != nil {
			s = *v
		}
	}
	if t := strings.TrimSpace(s); t != "" {
		return t
	}
	return fallback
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
