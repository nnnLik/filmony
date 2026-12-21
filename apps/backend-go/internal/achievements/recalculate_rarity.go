package achievements

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// RecalculateRarity recomputes holders_count, eligible_users_count, rarity_percent for catalog rows.
func RecalculateRarity(ctx context.Context, queries *db.Queries, achievementID *int) error {
	eligible64, err := queries.CountEligibleAchievementRaters(ctx)
	if err != nil {
		return err
	}
	eligible := int(eligible64)
	now := time.Now().UTC()
	nowTz := pgtype.Timestamptz{Time: now, Valid: true}

	var ids []int32
	if achievementID != nil {
		id, err := queries.GetAchievementID(ctx, int32(*achievementID))
		if err != nil {
			return err
		}
		ids = []int32{id}
	} else {
		ids, err = queries.ListAchievementIDs(ctx)
		if err != nil {
			return err
		}
	}

	for _, id := range ids {
		holders64, err := queries.CountAchievementHolders(ctx, id)
		if err != nil {
			return err
		}
		holders := int(holders64)
		rarity := ComputeRarityPercent(holders, eligible)
		if err := queries.UpdateAchievementRarityStats(ctx, db.UpdateAchievementRarityStatsParams{
			ID:                 id,
			HoldersCount:       int32(holders),
			EligibleUsersCount: int32(eligible),
			RarityPercent:      pgconv.NumericFromFloatPtr(rarity),
			RarityCalculatedAt: nowTz,
		}); err != nil {
			return err
		}
	}
	return nil
}
