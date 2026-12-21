package watchlist

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MembershipResponse matches WatchlistMembershipResponse.
type MembershipResponse struct {
	InWatchlist bool `json:"in_watchlist"`
}

// HasEntry reports whether the user has a watchlist entry for card_id.
func HasEntry(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, cardID string) (bool, error) {
	var id int
	err := pool.QueryRow(ctx, `
SELECT id FROM watchlist_entry
WHERE user_id = $1 AND card_id = $2
LIMIT 1`, userID, cardID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
