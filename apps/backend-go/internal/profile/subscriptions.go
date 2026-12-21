package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	rows, err := db.New(pool).ListUsersExceptForSubscriptions(ctx, pgconv.UUID(targetUserID))
	if err != nil {
		return SubscriptionListResponse{}, err
	}
	items := make([]SubscriptionListItem, 0, len(rows))
	for _, row := range rows {
		it := SubscriptionListItem{
			ID: pgconv.FromUUID(row.ID), ProfileSlug: row.ProfileSlug,
			Username: pgconv.TextPtr(row.Username), FirstName: pgconv.TextPtr(row.FirstName),
			LastName: pgconv.TextPtr(row.LastName), PhotoURL: pgconv.TextPtr(row.PhotoUrl),
			DisplayName: pgconv.TextPtr(row.DisplayName), RelationType: "following",
		}
		items = append(items, it)
	}
	return SubscriptionListResponse{Items: items}, nil
}
