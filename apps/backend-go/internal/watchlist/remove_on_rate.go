package watchlist

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	queries := db.New(pool)
	targets := resolvedTargetsForRatedCard(ctx, pool, id)
	cardIDs := make(map[string]struct{})
	for _, t := range targets {
		if t.cardID != "" {
			cardIDs[t.cardID] = struct{}{}
		}
		if t.filmID != nil {
			legacyIDs, err := legacyCatalogCardIDsForFilm(ctx, queries, *t.filmID)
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
	return queries.DeleteWatchlistEntriesForUserAndCardIDs(ctx, db.DeleteWatchlistEntriesForUserAndCardIDsParams{
		UserID:  pgconv.UUID(userID),
		Column2: keys,
	})
}

func resolvedTargetsForRatedCard(ctx context.Context, pool *pgxpool.Pool, id RatedCardIdentity) []resolvedTarget {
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
	return out
}

func parseKinopoiskExt(ext string) int {
	kp, _ := strconv.Atoi(ext)
	return kp
}

func legacyCatalogCardIDsForFilm(ctx context.Context, queries *db.Queries, filmID int) ([]string, error) {
	return queries.ListCatalogItemIDStringsByFilmID(ctx, pgtype.Int4{Int32: int32(filmID), Valid: true})
}
