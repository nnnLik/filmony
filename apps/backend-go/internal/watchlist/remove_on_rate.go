package watchlist

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RatedCardIdentity locates watchlist rows to drop after the user saves a rated card (rating >= 1).
type RatedCardIdentity struct {
	FilmID        *int
	CatalogItemID *int
	Provider      string
	ExternalID    *string
	SourceURL     *string
}

// RemoveEntriesForRatedCard deletes watchlist_entry rows that refer to the same work as a rated user_card.
func RemoveEntriesForRatedCard(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, id RatedCardIdentity) error {
	targets, err := resolvedTargetsForRatedCard(ctx, pool, id)
	if err != nil {
		return err
	}
	cardIDs := make(map[string]struct{})
	for _, t := range targets {
		if t.cardID != "" {
			cardIDs[t.cardID] = struct{}{}
		}
		if t.filmID != nil {
			legacyIDs, err := legacyCatalogCardIDsForFilm(ctx, pool, *t.filmID)
			if err != nil {
				return err
			}
			for _, cid := range legacyIDs {
				cardIDs[cid] = struct{}{}
			}
		}
		if t.catalogItemID != nil {
			cardIDs[strconv.Itoa(*t.catalogItemID)] = struct{}{}
		}
	}
	if len(cardIDs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(cardIDs))
	for k := range cardIDs {
		keys = append(keys, k)
	}
	_, err = pool.Exec(ctx, `
DELETE FROM watchlist_entry
WHERE user_id = $1 AND card_id = ANY($2::text[])`, userID, keys)
	return err
}

func resolvedTargetsForRatedCard(ctx context.Context, pool *pgxpool.Pool, id RatedCardIdentity) ([]resolvedTarget, error) {
	var out []resolvedTarget
	if id.FilmID != nil {
		if t, err := resolveFilmTarget(ctx, pool, *id.FilmID); err == nil {
			out = append(out, t)
		}
	}
	if id.CatalogItemID != nil {
		if t, err := resolveCatalogTarget(ctx, pool, *id.CatalogItemID); err == nil {
			out = append(out, t)
		}
	}
	if id.SourceURL != nil && *id.SourceURL != "" {
		if t, err := resolveCardIDTarget(ctx, pool, *id.SourceURL, nil); err == nil {
			out = append(out, t)
		}
	}
	ext := id.ExternalID
	if ext != nil && *ext != "" {
		switch id.Provider {
		case "youtube":
			if t, err := resolveCardIDTarget(ctx, pool, CardIDForYoutube(*ext), nil); err == nil {
				out = append(out, t)
			}
		case "rawg":
			if t, err := resolveCardIDTarget(ctx, pool, CardIDForRawg(*ext), nil); err == nil {
				out = append(out, t)
			}
		case "kinopoisk":
			if t, err := resolveCardIDTarget(ctx, pool, CardIDForKinopoisk(parseKinopoiskExt(*ext)), nil); err == nil {
				out = append(out, t)
			}
		}
	}
	return out, nil
}

func parseKinopoiskExt(ext string) int {
	kp, _ := strconv.Atoi(ext)
	return kp
}

func legacyCatalogCardIDsForFilm(ctx context.Context, pool *pgxpool.Pool, filmID int) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT id::text FROM catalog_item WHERE film_id = $1`, filmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
