package genres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/genreslug"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// ResolveBySlug matches ResolveGenreBySlugService (scans film.genres arrays).
func ResolveBySlug(ctx context.Context, pool *pgxpool.Pool, slug string) (string, error) {
	normalized := strings.TrimSpace(strings.ToLower(slug))
	if normalized == "" {
		return "", nil
	}
	rows, err := db.New(pool).ListFilmGenresForSlugResolve(ctx)
	if err != nil {
		return "", err
	}
	for _, raw := range rows {
		for _, g := range filmjson.SliceFromJSON(raw) {
			name := strings.TrimSpace(g)
			if name == "" {
				continue
			}
			if genreslug.Slug(name) == normalized {
				return name, nil
			}
		}
	}
	return "", nil
}
