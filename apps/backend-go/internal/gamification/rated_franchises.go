package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/franchises"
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
	rows, err := pool.Query(ctx, `
SELECT f.franchise_key, COUNT(uc.id)
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
  AND f.franchise_key IS NOT NULL
GROUP BY f.franchise_key
ORDER BY COUNT(uc.id) DESC, f.franchise_key ASC`, userID)
	if err != nil {
		return RatedFranchisesList{}, err
	}
	defer rows.Close()
	var items []RatedFranchiseItem
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return RatedFranchisesList{}, err
		}
		label, err := franchises.ResolveLabel(ctx, pool, key)
		if err != nil {
			return RatedFranchisesList{}, err
		}
		items = append(items, RatedFranchiseItem{
			FranchiseKey: key,
			Label:        label,
			Count:        count,
		})
	}
	if items == nil {
		items = []RatedFranchiseItem{}
	}
	return RatedFranchisesList{Items: items}, rows.Err()
}
