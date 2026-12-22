package films

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ListCommunityCards resolves catalog_item_id then delegates to catalog package.
func ListCommunityCards(ctx context.Context, pool *pgxpool.Pool, filmID int, cursor string, limit int) (catalog.CommunityCardsPage, error) {
	var catalogItemID *int
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return catalog.CommunityCardsPage{}, err
	}
	cid, err := db.New(pool).GetCatalogItemIDByFilmID(ctx, pgtype.Int4{Int32: filmID32, Valid: true})
	if err == nil {
		v := int(cid)
		catalogItemID = &v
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
