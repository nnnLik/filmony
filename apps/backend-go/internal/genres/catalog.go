package genres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
	"github.com/filmony/filmony/backend-go/internal/genreslug"
)

var ErrInvalidCursor = errors.New("invalid cursor")

type CatalogItem struct {
	Slug       string `json:"slug"`
	Genre      string `json:"genre"`
	FilmsCount int    `json:"films_count"`
}

type CatalogPage struct {
	Items      []CatalogItem `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

// ListCatalog matches ListGenresCatalogService.
func ListCatalog(ctx context.Context, pool *pgxpool.Pool, cursor string, limit int) (CatalogPage, error) {
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	const q = `
SELECT f.genres
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE ` + card.RatedCardSQLSuffix
	rows, err := pool.Query(ctx, q)
	if err != nil {
		return CatalogPage{}, err
	}
	defer rows.Close()

	slugToGenre := map[string]string{}
	slugCounts := map[string]int{}
	for rows.Next() {
		var genres []string
		if err := rows.Scan(&genres); err != nil {
			return CatalogPage{}, err
		}
		seen := map[string]struct{}{}
		for _, g := range genres {
			name := strings.TrimSpace(g)
			if name == "" {
				continue
			}
			slug := genreslug.Slug(name)
			if _, ok := seen[slug]; ok {
				continue
			}
			seen[slug] = struct{}{}
			if _, ok := slugToGenre[slug]; !ok {
				slugToGenre[slug] = name
			}
			slugCounts[slug]++
		}
	}
	if err := rows.Err(); err != nil {
		return CatalogPage{}, err
	}

	sorted := make([][2]interface{}, 0, len(slugCounts))
	for slug, count := range slugCounts {
		sorted = append(sorted, [2]interface{}{slug, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		ci := sorted[i][1].(int)
		cj := sorted[j][1].(int)
		if ci != cj {
			return ci > cj
		}
		return sorted[i][0].(string) < sorted[j][0].(string)
	})

	start := 0
	if cursor != "" {
		cursorCount, cursorSlug, ok := decodeGenresCursor(cursor)
		if !ok {
			return CatalogPage{}, ErrInvalidCursor
		}
		start = len(sorted)
		for idx, pair := range sorted {
			s := pair[0].(string)
			c := pair[1].(int)
			if c < cursorCount || (c == cursorCount && s < cursorSlug) {
				start = idx
				break
			}
		}
	}

	end := start + limit + 1
	if end > len(sorted) {
		end = len(sorted)
	}
	visible := sorted[start:end]
	hasMore := len(visible) > limit
	page := visible
	if hasMore {
		page = visible[:limit]
	}
	items := make([]CatalogItem, 0, len(page))
	for _, pair := range page {
		slug := pair[0].(string)
		count := pair[1].(int)
		genre := slugToGenre[slug]
		if genre == "" {
			genre = slug
		}
		items = append(items, CatalogItem{Slug: slug, Genre: genre, FilmsCount: count})
	}
	var next *string
	if hasMore && len(page) > 0 {
		last := page[len(page)-1]
		s := encodeGenresCursor(last[1].(int), last[0].(string))
		next = &s
	}
	if items == nil {
		items = []CatalogItem{}
	}
	return CatalogPage{Items: items, NextCursor: next}, nil
}

func encodeGenresCursor(filmsCount int, slug string) string {
	return fmt.Sprintf("%d:%s", filmsCount, slug)
}

func decodeGenresCursor(cursor string) (int, string, bool) {
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 {
		return 0, "", false
	}
	var count int
	if _, err := fmt.Sscanf(parts[0], "%d", &count); err != nil || count < 0 {
		return 0, "", false
	}
	slug := strings.TrimSpace(parts[1])
	if slug == "" {
		return 0, "", false
	}
	return count, slug, true
}
