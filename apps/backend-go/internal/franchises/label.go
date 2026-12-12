package franchises

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	kpFranchiseKeyRE     = regexp.MustCompile(`^kp_franchise:(\d+)$`)
	tmdbCollectionKeyRE = regexp.MustCompile(`^tmdb_collection:(\d+)$`)
)

func parseFranchiseMinKinopoiskID(franchiseKey string) (int, bool) {
	m := kpFranchiseKeyRE.FindStringSubmatch(strings.TrimSpace(franchiseKey))
	if m == nil {
		return 0, false
	}
	id, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return id, true
}

func parseFranchiseTmdbCollectionID(franchiseKey string) (int, bool) {
	m := tmdbCollectionKeyRE.FindStringSubmatch(strings.TrimSpace(franchiseKey))
	if m == nil {
		return 0, false
	}
	id, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return id, true
}

// FranchiseFallbackLabel mirrors franchise_fallback_label in Python.
func FranchiseFallbackLabel(franchiseKey string) string {
	if minID, ok := parseFranchiseMinKinopoiskID(franchiseKey); ok {
		return fmt.Sprintf("Серия #%d", minID)
	}
	if collID, ok := parseFranchiseTmdbCollectionID(franchiseKey); ok {
		return fmt.Sprintf("Коллекция #%d", collID)
	}
	s := strings.TrimSpace(franchiseKey)
	if s == "" {
		return "Франшиза"
	}
	return s
}

func collectionNameFromSnapshot(snapshot []byte) *string {
	if len(snapshot) == 0 {
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(snapshot, &root); err != nil {
		return nil
	}
	coll, _ := root["belongs_to_collection"].(map[string]any)
	if coll == nil {
		return nil
	}
	name, _ := coll["name"].(string)
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	return &name
}

// ResolveLabel matches resolve_franchise_label (single key).
func ResolveLabel(ctx context.Context, pool *pgxpool.Pool, franchiseKey string) (string, error) {
	key := strings.TrimSpace(franchiseKey)
	if key == "" {
		return FranchiseFallbackLabel(key), nil
	}

	if minKp, ok := parseFranchiseMinKinopoiskID(key); ok {
		var title *string
		err := pool.QueryRow(ctx, `SELECT title FROM film WHERE kinopoisk_id = $1 LIMIT 1`, minKp).Scan(&title)
		if err == nil && title != nil && strings.TrimSpace(*title) != "" {
			return strings.TrimSpace(*title), nil
		}
	}

	if _, ok := parseFranchiseTmdbCollectionID(key); ok {
		rows, err := pool.Query(ctx, `
SELECT tmdb_detail_snapshot_json FROM film
WHERE franchise_key = $1 AND tmdb_detail_snapshot_json IS NOT NULL
ORDER BY kinopoisk_id ASC NULLS LAST, id ASC`, key)
		if err != nil {
			return FranchiseFallbackLabel(key), err
		}
		defer rows.Close()
		for rows.Next() {
			var snap []byte
			if err := rows.Scan(&snap); err != nil {
				return FranchiseFallbackLabel(key), err
			}
			if name := collectionNameFromSnapshot(snap); name != nil {
				return *name, nil
			}
		}
		if err := rows.Err(); err != nil {
			return FranchiseFallbackLabel(key), err
		}
	}

	var title *string
	err := pool.QueryRow(ctx, `
SELECT title FROM film
WHERE franchise_key = $1
ORDER BY kinopoisk_id ASC NULLS LAST, id ASC
LIMIT 1`, key).Scan(&title)
	if err == nil && title != nil && strings.TrimSpace(*title) != "" {
		return strings.TrimSpace(*title), nil
	}

	return FranchiseFallbackLabel(key), nil
}