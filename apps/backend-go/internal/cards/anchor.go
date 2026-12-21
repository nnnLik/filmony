package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("movie card not found")

func loadTitleAnchor(ctx context.Context, pool *pgxpool.Pool, cardID int) (*int, *int, error) {
	var filmID, catalogID *int
	err := pool.QueryRow(ctx, `
SELECT film_id, catalog_item_id FROM user_card WHERE id = $1`, cardID).Scan(&filmID, &catalogID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	return filmID, catalogID, nil
}

// ListFollowingRatingsForCard returns following ratings for the card's film or catalog item.
func ListFollowingRatingsForCard(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, cardID int) (FollowingRatingsList, error) {
	filmID, catalogID, err := loadTitleAnchor(ctx, pool, cardID)
	if err != nil {
		return FollowingRatingsList{}, err
	}
	return ListFollowingRatingsForTitle(ctx, pool, viewerID, filmID, catalogID)
}
