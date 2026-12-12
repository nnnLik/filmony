package achievements

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListForUser returns merged catalog + unlock state for GET /api/me/achievements.
func ListForUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ListResponse, error) {
	achRows, err := pool.Query(ctx, `
SELECT id, slug, kind, family_slug, tier, target_value, progress_metric, sort_order,
       collection_slug, title, description, icon_key, holders_count, eligible_users_count,
       rarity_percent, rarity_calculated_at
FROM achievement
ORDER BY sort_order, slug`)
	if err != nil {
		return ListResponse{}, err
	}
	defer achRows.Close()

	type achRow struct {
		id             int
		slug           string
		kind           string
		familySlug     *string
		tier           *int
		targetValue    *int
		progressMetric *string
		sortOrder      int
		collectionSlug *string
		title          string
		description    *string
		iconKey        *string
		holders        int
		eligible       int
		rarityPct      *float64
		rarityCalcAt   *time.Time
	}
	var catalog []achRow
	var achievementIDs []int
	for achRows.Next() {
		var a achRow
		if err := achRows.Scan(&a.id, &a.slug, &a.kind, &a.familySlug, &a.tier, &a.targetValue,
			&a.progressMetric, &a.sortOrder, &a.collectionSlug, &a.title, &a.description, &a.iconKey,
			&a.holders, &a.eligible, &a.rarityPct, &a.rarityCalcAt); err != nil {
			return ListResponse{}, err
		}
		catalog = append(catalog, a)
		achievementIDs = append(achievementIDs, a.id)
	}
	if err := achRows.Err(); err != nil {
		return ListResponse{}, err
	}
	if len(catalog) == 0 {
		return ListResponse{Items: []ItemResponse{}}, nil
	}

	unlocked, err := loadUnlocks(ctx, pool, userID, achievementIDs)
	if err != nil {
		return ListResponse{}, err
	}
	pins, err := loadPins(ctx, pool, userID, achievementIDs)
	if err != nil {
		return ListResponse{}, err
	}
	collProgress, err := loadCollectionProgress(ctx, pool, userID)
	if err != nil {
		return ListResponse{}, err
	}
	metrics, err := ComputeMetrics(ctx, pool, userID)
	if err != nil {
		return ListResponse{}, err
	}

	items := make([]ItemResponse, 0, len(catalog))
	for _, a := range catalog {
		var progCur, progTgt *int
		if a.kind == "collection" {
			if a.collectionSlug != nil {
				if p, ok := collProgress[*a.collectionSlug]; ok {
					progCur, progTgt = &p.rated, &p.total
				}
			}
		} else if a.progressMetric != nil && a.targetValue != nil {
			v := metrics.valueFor(*a.progressMetric)
			progCur = &v
			progTgt = a.targetValue
		}
		var unlockCtx json.RawMessage
		unlockedRow, isUnlocked := unlocked[a.id]
		if isUnlocked {
			unlockCtx = unlockedRow.context
		}
		slot, pinned := pins[a.id]
		var pinSlot *int
		if pinned {
			pinSlot = &slot
		}
		item := ItemResponse{
			Slug:               a.slug,
			Kind:               a.kind,
			FamilySlug:         a.familySlug,
			Tier:               a.tier,
			Title:              a.title,
			Description:        a.description,
			IconKey:            a.iconKey,
			CollectionSlug:     a.collectionSlug,
			TargetValue:        a.targetValue,
			ProgressCurrent:    progCur,
			ProgressTarget:     progTgt,
			ProgressPercent:    progressPercent(progCur, progTgt),
			Unlocked:           isUnlocked,
			UnlockContext:      unlockCtx,
			HoldersCount:       a.holders,
			EligibleUsersCount: a.eligible,
			RarityPercent:      a.rarityPct,
			RarityTier:         RarityTierForPercent(a.rarityPct),
			IsPinned:           pinned,
			PinSlotIndex:       pinSlot,
			SortOrder:          a.sortOrder,
			RarityCalculatedAt: timePtr(derefTime(a.rarityCalcAt)),
		}
		if isUnlocked {
			item.UnlockedAt = timePtr(unlockedRow.unlockedAt)
		}
		items = append(items, item)
	}
	return ListResponse{Items: items}, nil
}

type unlockInfo struct {
	unlockedAt time.Time
	context    json.RawMessage
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func loadUnlocks(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, ids []int) (map[int]unlockInfo, error) {
	rows, err := pool.Query(ctx, `
SELECT achievement_id, unlocked_at, unlock_context
FROM user_achievement
WHERE user_id = $1 AND achievement_id = ANY($2)`, userID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]unlockInfo{}
	for rows.Next() {
		var achID int
		var info unlockInfo
		var rawCtx []byte
		if err := rows.Scan(&achID, &info.unlockedAt, &rawCtx); err != nil {
			return nil, err
		}
		if len(rawCtx) > 0 {
			info.context = json.RawMessage(rawCtx)
		}
		out[achID] = info
	}
	return out, rows.Err()
}

func loadPins(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, ids []int) (map[int]int, error) {
	rows, err := pool.Query(ctx, `
SELECT achievement_id, slot_index
FROM user_achievement_pin
WHERE user_id = $1 AND achievement_id = ANY($2)`, userID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]int{}
	for rows.Next() {
		var achID, slot int
		if err := rows.Scan(&achID, &slot); err != nil {
			return nil, err
		}
		out[achID] = slot
	}
	return out, rows.Err()
}

type collProg struct {
	rated, total int
}

func loadCollectionProgress(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (map[string]collProg, error) {
	rows, err := pool.Query(ctx, `
SELECT c.slug, ucp.rated_count, ucp.total_count
FROM user_collection_progress ucp
JOIN collection c ON c.id = ucp.collection_id
WHERE ucp.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]collProg{}
	for rows.Next() {
		var slug string
		var p collProg
		if err := rows.Scan(&slug, &p.rated, &p.total); err != nil {
			return nil, err
		}
		out[slug] = p
	}
	return out, rows.Err()
}
