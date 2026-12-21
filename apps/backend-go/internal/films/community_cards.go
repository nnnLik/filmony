package films

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
)

// ListCommunityCards resolves catalog_item_id then delegates to catalog package.
func ListCommunityCards(ctx context.Context, pool *pgxpool.Pool, filmID int, cursor string, limit int) (catalog.CommunityCardsPage, error) {
	var catalogItemID *int
	var cid int
	err := pool.QueryRow(ctx, `SELECT id FROM catalog_item WHERE film_id = $1 LIMIT 1`, filmID).Scan(&cid)
	if err == nil {
		catalogItemID = &cid
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return catalog.CommunityCardsPage{}, err
	}
	fid := filmID
	page, err := catalog.ListCommunityCards(ctx, pool, cursor, limit, catalogItemID, &fid)
	if errors.Is(err, catalog.ErrInvalidCursor) {
		return catalog.CommunityCardsPage{}, catalog.ErrInvalidCursor
	}
	return page, err
}
