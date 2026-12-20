package medianews

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound when media news cluster is missing.
var ErrNotFound = errors.New("media news not found")

// GetByID loads one cluster with the same JSON shape as feed items plus engagement fields.
func GetByID(ctx context.Context, pool *pgxpool.Pool, clusterID int, viewerID uuid.UUID) (map[string]any, error) {
	items, err := HydrateClusters(ctx, pool, viewerID, []int{clusterID})
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return items[0], nil
}
