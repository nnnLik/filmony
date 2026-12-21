package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListSubscriptions returns all other members as following (subscriptions disabled in write API).
func ListSubscriptions(ctx context.Context, pool *pgxpool.Pool, targetUserID uuid.UUID) (SubscriptionListResponse, error) {
	ok, err := UserExists(ctx, pool, targetUserID)
	if err != nil {
		return SubscriptionListResponse{}, err
	}
	if !ok {
		return SubscriptionListResponse{}, ErrNotFound
	}
	const q = `
SELECT id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM "user"
WHERE id <> $1
ORDER BY profile_slug ASC`
	rows, err := pool.Query(ctx, q, targetUserID)
	if err != nil {
		return SubscriptionListResponse{}, err
	}
	defer rows.Close()
	items := make([]SubscriptionListItem, 0)
	for rows.Next() {
		var it SubscriptionListItem
		if err := rows.Scan(
			&it.ID, &it.ProfileSlug, &it.Username, &it.FirstName, &it.LastName, &it.PhotoURL, &it.DisplayName,
		); err != nil {
			return SubscriptionListResponse{}, err
		}
		it.RelationType = "following"
		items = append(items, it)
	}
	return SubscriptionListResponse{Items: items}, rows.Err()
}
