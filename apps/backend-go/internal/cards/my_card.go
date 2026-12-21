package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MyCardIDForLinkedFilm returns the viewer's card id for a film, if any.
func MyCardIDForLinkedFilm(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, filmID int) (*int, error) {
	var id int
	err := pool.QueryRow(ctx, `
SELECT id FROM user_card WHERE user_id = $1 AND film_id = $2 LIMIT 1`, userID, filmID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// MyCardIDForCatalogItem returns the viewer's non-planned card for a catalog item.
func MyCardIDForCatalogItem(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, catalogItemID int) (*int, error) {
	var id int
	err := pool.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND catalog_item_id = $2 AND is_planned IS FALSE
LIMIT 1`, userID, catalogItemID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}
