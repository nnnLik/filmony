package mentions

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	mentionTokenRE = regexp.MustCompile(`⟦@([^⟧]+)⟧`)
	slugRE         = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)
)

// RecipientUserIDs parses ⟦@profile_slug⟧ tokens and resolves them to user ids (deduped, order preserved).
// Excludes the author. Returns empty slice when no valid mentions.
func RecipientUserIDs(ctx context.Context, pool *pgxpool.Pool, authorID uuid.UUID, body string) ([]uuid.UUID, error) {
	matches := mentionTokenRE.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil, nil
	}
	seenSlug := make(map[string]struct{})
	var slugs []string
	for _, m := range matches {
		raw := strings.TrimSpace(m[1])
		if raw == "" || !slugRE.MatchString(raw) {
			return nil, fmt.Errorf("invalid mention token")
		}
		lower := strings.ToLower(raw)
		if _, ok := seenSlug[lower]; ok {
			continue
		}
		seenSlug[lower] = struct{}{}
		slugs = append(slugs, lower)
	}
	if len(slugs) == 0 {
		return nil, nil
	}
	rows, err := pool.Query(ctx, `
SELECT id, lower(profile_slug) FROM "user" WHERE lower(profile_slug) = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	bySlug := make(map[string]uuid.UUID, len(slugs))
	for rows.Next() {
		var id uuid.UUID
		var lower string
		if err := rows.Scan(&id, &lower); err != nil {
			return nil, err
		}
		bySlug[lower] = id
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []uuid.UUID
	seenID := make(map[uuid.UUID]struct{})
	for _, s := range slugs {
		id, ok := bySlug[s]
		if !ok {
			return nil, fmt.Errorf("unknown profile in mention")
		}
		if id == authorID {
			return nil, fmt.Errorf("cannot mention yourself")
		}
		if _, dup := seenID[id]; dup {
			continue
		}
		seenID[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}
