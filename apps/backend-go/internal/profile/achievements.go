package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	const q = `
SELECT a.slug, a.kind, a.family_slug, a.tier, a.title, a.description, a.icon_key, a.collection_slug,
       ua.unlocked_at, ua.unlock_context, a.holders_count, a.eligible_users_count,
       a.rarity_percent, a.rarity_calculated_at, p.slot_index
FROM user_achievement_pin p
JOIN achievement a ON a.id = p.achievement_id
JOIN user_achievement ua ON ua.user_id = p.user_id AND ua.achievement_id = p.achievement_id
WHERE p.user_id = $1
ORDER BY p.slot_index`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PinnedAchievement
	for rows.Next() {
		var item PinnedAchievement
		var tier *int
		var rarity *float64
		if err := rows.Scan(
			&item.Slug, &item.Kind, &item.FamilySlug, &tier, &item.Title, &item.Description,
			&item.IconKey, &item.CollectionSlug, &item.UnlockedAt, &item.UnlockContext,
			&item.HoldersCount, &item.EligibleUsersCount, &rarity, &item.RarityCalculatedAt, &item.SlotIndex,
		); err != nil {
			return nil, err
		}
		item.Tier = tier
		item.RarityPercent = rarity
		item.RarityTier = rarityTier(rarity)
		out = append(out, item)
	}
	if out == nil {
		out = []PinnedAchievement{}
	}
	return out, rows.Err()
}

// GetRarestAchievement returns the rarest unlocked achievement or nil.
func GetRarestAchievement(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (*RarestAchievement, error) {
	const q = `
SELECT a.slug, a.kind, a.family_slug, a.tier, a.title, a.description, a.icon_key, a.collection_slug,
       ua.unlocked_at, ua.unlock_context, a.holders_count, a.eligible_users_count,
       a.rarity_percent, a.rarity_calculated_at
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1 AND a.rarity_percent IS NOT NULL
ORDER BY a.rarity_percent ASC, ua.unlocked_at DESC
LIMIT 1`
	var item RarestAchievement
	var tier *int
	var rarity *float64
	err := pool.QueryRow(ctx, q, userID).Scan(
		&item.Slug, &item.Kind, &item.FamilySlug, &tier, &item.Title, &item.Description,
		&item.IconKey, &item.CollectionSlug, &item.UnlockedAt, &item.UnlockContext,
		&item.HoldersCount, &item.EligibleUsersCount, &rarity, &item.RarityCalculatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	item.Tier = tier
	item.RarityPercent = rarity
	item.RarityTier = rarityTier(rarity)
	return &item, nil
}
