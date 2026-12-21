package search

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserHit struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	DisplayName *string   `json:"display_name"`
	PhotoURL    *string   `json:"photo_url"`
}

func SearchCatalogUsers(ctx context.Context, pool *pgxpool.Pool, query string, limit int) ([]UserHit, error) {
	cap := limit
	if cap < 1 {
		cap = 1
	}
	pattern := "%" + EscapeILIKEPattern(query) + "%"
	const q = `
SELECT id, profile_slug, username, display_name, photo_url
FROM "user"
WHERE display_name ILIKE $1 ESCAPE '\'
   OR username ILIKE $1 ESCAPE '\'
   OR profile_slug ILIKE $1 ESCAPE '\'
ORDER BY display_name ASC NULLS LAST, profile_slug ASC
LIMIT $2`
	rows, err := pool.Query(ctx, q, pattern, cap)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserHit
	for rows.Next() {
		var u UserHit
		if err := rows.Scan(&u.ID, &u.ProfileSlug, &u.Username, &u.DisplayName, &u.PhotoURL); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if out == nil {
		out = []UserHit{}
	}
	return out, rows.Err()
}
