package cards

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// GetDetail loads GET /api/cards/{card_id}.
func GetDetail(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, cardID int, viewerID uuid.UUID) (Detail, error) {
	details, err := hydrateDetails(ctx, pool, queries, []int{cardID}, viewerID)
	if err != nil {
		return Detail{}, err
	}
	if len(details) == 0 {
		return Detail{}, ErrNotFound
	}
	return details[0], nil
}
