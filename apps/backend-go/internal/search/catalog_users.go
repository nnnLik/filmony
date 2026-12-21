package search

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type UserHit struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	DisplayName *string   `json:"display_name"`
	PhotoURL    *string   `json:"photo_url"`
}

func SearchCatalogUsers(ctx context.Context, pool *pgxpool.Pool, query string, limit int) ([]UserHit, error) {
	cap := limit
	if cap < 1 {
		cap = 1
	}
	pattern := "%" + EscapeILIKEPattern(query) + "%"
	rows, err := db.New(pool).SearchUsersByILIKEPattern(ctx, db.SearchUsersByILIKEPatternParams{
		LikeEscape: []byte(pattern),
		Limit:      int32(cap),
	})
	if err != nil {
		return nil, err
	}
	out := make([]UserHit, 0, len(rows))
	for _, r := range rows {
		out = append(out, UserHit{
			ID:          pgconv.FromUUID(r.ID),
			ProfileSlug: r.ProfileSlug,
			Username:    pgconv.TextPtr(r.Username),
			DisplayName: pgconv.TextPtr(r.DisplayName),
			PhotoURL:    pgconv.TextPtr(r.PhotoUrl),
		})
	}
	if out == nil {
		out = []UserHit{}
	}
	return out, nil
}
