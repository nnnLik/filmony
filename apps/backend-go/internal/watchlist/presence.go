package watchlist

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// MembershipResponse matches WatchlistMembershipResponse.
type MembershipResponse struct {
	InWatchlist bool `json:"in_watchlist"`
}

// HasEntry reports whether the user has a watchlist entry for card_id.
func HasEntry(ctx context.Context, queries *db.Queries, userID uuid.UUID, cardID string) (bool, error) {
	_, err := queries.GetWatchlistEntryIDByUserAndCardID(ctx, db.GetWatchlistEntryIDByUserAndCardIDParams{
		UserID: pgconv.UUID(userID),
		CardID: cardID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
