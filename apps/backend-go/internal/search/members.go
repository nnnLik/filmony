package search

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const membersDefaultLimit = 200
const membersMaxLimit = 500

// MembersPage matches CommunityMembersResponse.
type MembersPage struct {
	Items []SuggestedUser `json:"items"`
}

// ListCommunityMembers matches ListCommunityMembersService.execute.
func ListCommunityMembers(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, limit int) (MembersPage, error) {
	cap := membersDefaultLimit
	if limit != 0 {
		cap = limit
		if cap < 1 {
			cap = 1
		}
		if cap > membersMaxLimit {
			cap = membersMaxLimit
		}
	}

	const q = `
SELECT id FROM "user"
WHERE id != $1
ORDER BY display_name ASC NULLS LAST, profile_slug ASC
LIMIT $2`
	rows, err := pool.Query(ctx, q, viewerID, cap)
	if err != nil {
		return MembersPage{}, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return MembersPage{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return MembersPage{}, err
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return MembersPage{}, err
	}
	users, err := usersByIDsOrdered(ctx, pool, ids, stats)
	if err != nil {
		return MembersPage{}, err
	}
	if users == nil {
		users = []SuggestedUser{}
	}
	return MembersPage{Items: users}, nil
}
