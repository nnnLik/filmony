package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

func rarityTier(percent *float64) *string {
	if percent == nil {
		return nil
	}
	p := *percent
	var tier string
	switch {
	case p <= 1:
		tier = "legendary"
	case p <= 5:
		tier = "epic"
	case p <= 15:
		tier = "rare"
	case p <= 40:
		tier = "uncommon"
	default:
		tier = "common"
	}
	return &tier
}

// ListPinnedAchievements returns pinned achievements for a profile.
func ListPinnedAchievements(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]PinnedAchievement, error) {
	rows, err := db.New(pool).ListPinnedAchievementsForProfile(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	var out []PinnedAchievement
	for _, row := range rows {
		item := PinnedAchievement{
			Slug: row.Slug, Kind: row.Kind, FamilySlug: pgconv.TextPtr(row.FamilySlug),
			Title: row.Title, Description: pgconv.TextPtr(row.Description), IconKey: pgconv.TextPtr(row.IconKey),
			CollectionSlug:     pgconv.TextPtr(row.CollectionSlug),
			UnlockedAt:         row.UnlockedAt.Time,
			UnlockContext:      row.UnlockContext,
			HoldersCount:       int(row.HoldersCount),
			EligibleUsersCount: int(row.EligibleUsersCount),
			RarityCalculatedAt: pgconv.TimestamptzPtr(row.RarityCalculatedAt),
			SlotIndex:          int(row.SlotIndex),
		}
		item.Tier = pgconv.Int2Ptr(row.Tier)
		rarity := pgconv.NumericPtr(row.RarityPercent)
		item.RarityPercent = rarity
		item.RarityTier = rarityTier(rarity)
		out = append(out, item)
	}
	if out == nil {
		out = []PinnedAchievement{}
	}
	return out, nil
}

// GetRarestAchievement returns the rarest unlocked achievement or nil.
func GetRarestAchievement(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (*RarestAchievement, error) {
	row, err := db.New(pool).GetRarestAchievementForProfile(ctx, pgconv.UUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	item := RarestAchievement{
		Slug: row.Slug, Kind: row.Kind, FamilySlug: pgconv.TextPtr(row.FamilySlug),
		Title: row.Title, Description: pgconv.TextPtr(row.Description), IconKey: pgconv.TextPtr(row.IconKey),
		CollectionSlug:     pgconv.TextPtr(row.CollectionSlug),
		UnlockedAt:         row.UnlockedAt.Time,
		UnlockContext:      row.UnlockContext,
		HoldersCount:       int(row.HoldersCount),
		EligibleUsersCount: int(row.EligibleUsersCount),
		RarityCalculatedAt: pgconv.TimestamptzPtr(row.RarityCalculatedAt),
	}
	item.Tier = pgconv.Int2Ptr(row.Tier)
	rarity := pgconv.NumericPtr(row.RarityPercent)
	item.RarityPercent = rarity
	item.RarityTier = rarityTier(rarity)
	return &item, nil
}
