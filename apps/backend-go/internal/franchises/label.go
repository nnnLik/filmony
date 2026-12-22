package franchises

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

var (
	kpFranchiseKeyRE    = regexp.MustCompile(`^kp_franchise:(\d+)$`)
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

func franchiseKeyPgText(key string) pgtype.Text {
	return pgtype.Text{String: key, Valid: true}
}

// ResolveLabel matches resolve_franchise_label (single key).
func ResolveLabel(ctx context.Context, pool *pgxpool.Pool, franchiseKey string) (string, error) {
	key := strings.TrimSpace(franchiseKey)
	if key == "" {
		return FranchiseFallbackLabel(key), nil
	}

	queries := db.New(pool)

	if minKp, ok := parseFranchiseMinKinopoiskID(key); ok {
		kp32, err := safeint.Int32FromInt(minKp)
		if err != nil {
			return FranchiseFallbackLabel(key), err
		}
		title, err := queries.GetFilmTitleByKinopoiskID(ctx, kp32)
		if err == nil && strings.TrimSpace(title) != "" {
			return strings.TrimSpace(title), nil
		}
	}

	if _, ok := parseFranchiseTmdbCollectionID(key); ok {
		snaps, err := queries.ListFilmTmdbSnapshotsByFranchiseKey(ctx, franchiseKeyPgText(key))
		if err != nil {
			return FranchiseFallbackLabel(key), err
		}
		for _, snap := range snaps {
			if name := collectionNameFromSnapshot(snap); name != nil {
				return *name, nil
			}
		}
	}

	title, err := queries.GetFirstFilmTitleByFranchiseKey(ctx, franchiseKeyPgText(key))
	if err == nil && strings.TrimSpace(title) != "" {
		return strings.TrimSpace(title), nil
	}

	return FranchiseFallbackLabel(key), nil
}
