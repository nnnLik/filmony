package genres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
)

// ResolveBySlug matches ResolveGenreBySlugService (scans film.genres arrays).
func ResolveBySlug(ctx context.Context, pool *pgxpool.Pool, slug string) (string, error) {
	normalized := strings.TrimSpace(strings.ToLower(slug))
	if normalized == "" {
		return "", nil
	}
	const q = `SELECT genres FROM film WHERE genres IS NOT NULL`
	rows, err := pool.Query(ctx, q)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var genres []string
		if err := rows.Scan(&genres); err != nil {
			return "", err
		}
		for _, g := range genres {
			name := strings.TrimSpace(g)
			if name == "" {
				continue
			}
			if genreslug.Slug(name) == normalized {
				return name, nil
			}
		}
	}
	return "", rows.Err()
}
