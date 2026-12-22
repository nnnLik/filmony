package search

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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

	limit32, err := safeint.Int32FromInt(cap)
	if err != nil {
		return MembersPage{}, err
	}
	rows, err := db.New(pool).ListCommunityMemberUserIDs(ctx, db.ListCommunityMemberUserIDsParams{
		ID:    pgconv.UUID(viewerID),
		Limit: limit32,
	})
	if err != nil {
		return MembersPage{}, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, id := range rows {
		ids = append(ids, pgconv.FromUUID(id))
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
