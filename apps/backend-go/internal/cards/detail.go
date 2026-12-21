package cards

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetDetail loads GET /api/cards/{card_id}.
func GetDetail(ctx context.Context, pool *pgxpool.Pool, cardID int, viewerID uuid.UUID) (Detail, error) {
	details, err := hydrateDetails(ctx, pool, []int{cardID}, viewerID)
	if err != nil {
		return Detail{}, err
	}
	if len(details) == 0 {
		return Detail{}, ErrNotFound
	}
	return details[0], nil
}
