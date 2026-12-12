package achievements

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Compare returns unlocked achievement diff for viewer vs target.
func Compare(ctx context.Context, pool *pgxpool.Pool, viewerID, targetID uuid.UUID) (ComparisonResponse, error) {
	viewer, err := loadCompared(ctx, pool, viewerID)
	if err != nil {
		return ComparisonResponse{}, err
	}
	target, err := loadCompared(ctx, pool, targetID)
	if err != nil {
		return ComparisonResponse{}, err
	}

	var shared, onlyViewer, onlyTarget []ComparedItem
	for slug, dto := range viewer {
		if _, ok := target[slug]; ok {
			shared = append(shared, dto)
		} else {
			onlyViewer = append(onlyViewer, dto)
		}
	}
	for slug, dto := range target {
		if _, ok := viewer[slug]; !ok {
			onlyTarget = append(onlyTarget, dto)
		}
	}

	sortCompared := func(items []ComparedItem) {
		sort.Slice(items, func(i, j int) bool {
			a, b := items[i].RarityPercent, items[j].RarityPercent
			if a == nil && b != nil {
				return false
			}
			if a != nil && b == nil {
				return true
			}
			if a == nil && b == nil {
				return items[i].Slug < items[j].Slug
			}
			if *a == *b {
				return items[i].Slug < items[j].Slug
			}
			return *a < *b
		})
	}
	sortCompared(shared)
	sortCompared(onlyViewer)
	sortCompared(onlyTarget)

	return ComparisonResponse{
		Shared:     shared,
		OnlyViewer: onlyViewer,
		OnlyTarget: onlyTarget,
	}, nil
}

func loadCompared(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (map[string]ComparedItem, error) {
	rows, err := pool.Query(ctx, `
SELECT a.slug, a.kind, a.title, a.description, a.icon_key, ua.unlocked_at, ua.unlock_context,
       a.holders_count, a.eligible_users_count, a.rarity_percent
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ComparedItem{}
	for rows.Next() {
		var item ComparedItem
		var desc, icon *string
		var rawCtx []byte
		var rarity *float64
		if err := rows.Scan(&item.Slug, &item.Kind, &item.Title, &desc, &icon,
			&item.UnlockedAt, &rawCtx, &item.HoldersCount, &item.EligibleUsersCount, &rarity); err != nil {
			return nil, err
		}
		item.Description = desc
		item.IconKey = icon
		if len(rawCtx) > 0 {
			item.UnlockContext = json.RawMessage(rawCtx)
		}
		item.RarityPercent = rarity
		item.RarityTier = RarityTierForPercent(rarity)
		item.UnlockedAt = item.UnlockedAt.UTC()
		out[item.Slug] = item
	}
	return out, rows.Err()
}
