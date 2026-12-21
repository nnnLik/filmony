package reactions

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
	const q = `
SELECT u.id, u.profile_slug, u.display_name, u.username, u.first_name, u.last_name, u.photo_url
FROM "user" u
JOIN user_reaction ur ON ur.user_id = u.id
WHERE ur.target_kind = $1 AND ur.target_id = $2 AND ur.reaction_type_id = $3
ORDER BY ur.id DESC
LIMIT $4`
	rows, err := pool.Query(ctx, q, targetKind, targetID, reactionTypeID, cap)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Actor
	for rows.Next() {
		var a Actor
		if err := rows.Scan(&a.ID, &a.ProfileSlug, &a.DisplayName, &a.Username, &a.FirstName, &a.LastName, &a.PhotoURL); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	if items == nil {
		items = []Actor{}
	}
	return items, rows.Err()
}
