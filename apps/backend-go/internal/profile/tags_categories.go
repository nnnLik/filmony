package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListMovieCardTags returns tag frequency for profile filters.
func ListMovieCardTags(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, limit int) (TagStatsPage, error) {
	if limit < 1 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}
	const q = `
SELECT t.tag, COUNT(*)::int
FROM card_tag t
JOIN user_card c ON c.id = t.card_id
WHERE c.user_id = $1
GROUP BY t.tag
ORDER BY COUNT(*) DESC, t.tag ASC
LIMIT $2`
	rows, err := pool.Query(ctx, q, userID, limit)
	if err != nil {
		return TagStatsPage{}, err
	}
	defer rows.Close()
	items := make([]TagStatItem, 0)
	for rows.Next() {
		var it TagStatItem
		if err := rows.Scan(&it.Tag, &it.UseCount); err != nil {
			return TagStatsPage{}, err
		}
		items = append(items, it)
	}
	return TagStatsPage{Items: items}, rows.Err()
}

// ListCardCategories lists shelves for public profile filter UI.
func ListCardCategories(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (CategoryListResponse, error) {
	const q = `
SELECT id, name, created_at
FROM user_card_category
WHERE user_id = $1
ORDER BY name ASC, id ASC`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return CategoryListResponse{}, err
	}
	defer rows.Close()
	items := make([]CategoryItem, 0)
	for rows.Next() {
		var it CategoryItem
		if err := rows.Scan(&it.ID, &it.Name, &it.CreatedAt); err != nil {
			return CategoryListResponse{}, err
		}
		items = append(items, it)
	}
	return CategoryListResponse{Items: items}, rows.Err()
}

func categoryOwned(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID int) (bool, error) {
	var n int
	err := pool.QueryRow(ctx, `
SELECT 1 FROM user_card_category WHERE id = $1 AND user_id = $2`, categoryID, userID).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
