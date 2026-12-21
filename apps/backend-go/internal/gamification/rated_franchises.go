package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// RatedFranchiseItem matches RatedFranchiseItemResponse.
type RatedFranchiseItem struct {
	FranchiseKey string `json:"franchise_key"`
	Label        string `json:"label"`
	Count        int    `json:"count"`
}

// RatedFranchisesList matches RatedFranchisesListResponse.
type RatedFranchisesList struct {
	Items []RatedFranchiseItem `json:"items"`
}

// ListRatedFranchises mirrors ListUserRatedFranchisesService.
func ListRatedFranchises(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (RatedFranchisesList, error) {
	sqlRows, err := db.New(pool).ListUserRatedFranchiseCounts(ctx, pgconv.UUID(userID))
	if err != nil {
		return RatedFranchisesList{}, err
	}
	var items []RatedFranchiseItem
	for _, row := range sqlRows {
		if !row.FranchiseKey.Valid {
			continue
		}
		key := row.FranchiseKey.String
		label, err := franchises.ResolveLabel(ctx, pool, key)
		if err != nil {
			return RatedFranchisesList{}, err
		}
		items = append(items, RatedFranchiseItem{
			FranchiseKey: key,
			Label:        label,
			Count:        int(row.Count),
		})
	}
	if items == nil {
		items = []RatedFranchiseItem{}
	}
	return RatedFranchisesList{Items: items}, nil
}
