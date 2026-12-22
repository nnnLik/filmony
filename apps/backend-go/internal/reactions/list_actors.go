package reactions

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

type Actor struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	DisplayName *string   `json:"display_name"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
}

var ErrInvalidTargetKind = errors.New("invalid target_kind")

// ListActors matches ListReactionActorsService.
func ListActors(
	ctx context.Context,
	pool *pgxpool.Pool,
	targetKind string,
	targetID, reactionTypeID, limit int,
) ([]Actor, error) {
	if targetKind == "" || len(targetKind) > 32 {
		return nil, ErrInvalidTargetKind
	}
	if targetID < 1 || reactionTypeID < 1 {
		return nil, errors.New("invalid id")
	}
	cap := limit
	if cap < 1 {
		cap = 50
	}
	if cap > 50 {
		cap = 50
	}
	targetID32, err := safeint.Int32FromInt(targetID)
	if err != nil {
		return nil, err
	}
	reactionTypeID32, err := safeint.Int32FromInt(reactionTypeID)
	if err != nil {
		return nil, err
	}
	limit32, err := safeint.Int32FromInt(cap)
	if err != nil {
		return nil, err
	}
	sqlRows, err := db.New(pool).ListReactionActorsForTarget(ctx, db.ListReactionActorsForTargetParams{
		TargetKind:     targetKind,
		TargetID:       targetID32,
		ReactionTypeID: reactionTypeID32,
		Limit:          limit32,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Actor, 0, len(sqlRows))
	for _, row := range sqlRows {
		items = append(items, Actor{
			ID:          fromPgUUID(row.ID),
			ProfileSlug: row.ProfileSlug,
			DisplayName: textPtr(row.DisplayName),
			Username:    textPtr(row.Username),
			FirstName:   textPtr(row.FirstName),
			LastName:    textPtr(row.LastName),
			PhotoURL:    textPtr(row.PhotoUrl),
		})
	}
	if items == nil {
		items = []Actor{}
	}
	return items, nil
}
