package api

import (
	"context"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

func (d *Deps) removeWatchlistAfterRatedCard(ctx context.Context, userID uuid.UUID, id watchlist.RatedCardIdentity) {
	if d.DB == nil || d.DB.Pool == nil {
		return
	}
	if err := watchlist.RemoveEntriesForRatedCard(ctx, d.DB.Pool, userID, id); err != nil {
		d.Logger.Error("remove watchlist on rate", "err", err, "user_id", userID.String())
	}
}

func (d *Deps) removeWatchlistForCardID(ctx context.Context, userID uuid.UUID, cardID int) {
	var id watchlist.RatedCardIdentity
	var ext, src *string
	err := d.DB.QueryRow(ctx, `
SELECT film_id, catalog_item_id, COALESCE(provider, ''), external_id, source_url
FROM user_card WHERE id = $1 AND user_id = $2`, cardID, userID).Scan(
		&id.FilmID, &id.CatalogItemID, &id.Provider, &ext, &src,
	)
	if err != nil {
		return
	}
	id.ExternalID = ext
	id.SourceURL = src
	d.removeWatchlistAfterRatedCard(ctx, userID, id)
}
