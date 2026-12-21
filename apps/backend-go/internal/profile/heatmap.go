package profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uncategorizedShelfName = "Без полки"

// ActivityHeatmap loads heatmap + shelf distribution for profile chrome.
func ActivityHeatmap(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, activityCategoryID *int) (ActivityHeatmapResponse, error) {
	if activityCategoryID != nil {
		ok, err := categoryOwned(ctx, pool, userID, *activityCategoryID)
		if err != nil {
			return ActivityHeatmapResponse{}, err
		}
		if !ok {
			return ActivityHeatmapResponse{}, ErrInvalidCategoryFilter
		}
	}
	today := time.Now().UTC()
	start, end := heatmapDateWindow(today)
	dist, err := loadActivityDistribution(ctx, pool, userID, start, end, activityCategoryID)
	if err != nil {
		return ActivityHeatmapResponse{}, err
	}
	catDist, err := loadCategoryDistribution(ctx, pool, userID)
	if err != nil {
		return ActivityHeatmapResponse{}, err
	}
	return ActivityHeatmapResponse{
		ActivityDistribution: dist,
		ActivityStart:        formatDate(start),
		ActivityEnd:          formatDate(end),
		CategoryDistribution: catDist,
	}, nil
}

func loadCategoryDistribution(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]CategoryDistribution, error) {
	const q = `
SELECT uc.user_card_category_id, c.name, COUNT(*)::int
FROM user_card uc
LEFT JOIN user_card_category c ON c.id = uc.user_card_category_id AND c.user_id = uc.user_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
GROUP BY uc.user_card_category_id, c.name
ORDER BY COUNT(*) DESC, c.name NULLS LAST`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CategoryDistribution
	for rows.Next() {
		var catID *int
		var name *string
		var count int
		if err := rows.Scan(&catID, &name, &count); err != nil {
			return nil, err
		}
		label := uncategorizedShelfName
		if name != nil && *name != "" {
			label = *name
		}
		out = append(out, CategoryDistribution{CategoryID: catID, Name: label, Count: count})
	}
	if out == nil {
		out = []CategoryDistribution{}
	}
	return out, rows.Err()
}
