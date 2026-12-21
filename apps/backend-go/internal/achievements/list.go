package achievements

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ListForUser returns merged catalog + unlock state for GET /api/me/achievements.
func ListForUser(ctx context.Context, queries *db.Queries, userID uuid.UUID) (ListResponse, error) {
	catalog, err := queries.ListAchievementsCatalogForUser(ctx)
	if err != nil {
		return ListResponse{}, err
	}
	if len(catalog) == 0 {
		return ListResponse{Items: []ItemResponse{}}, nil
	}

	achievementIDs := make([]int, len(catalog))
	achievementIDs32 := make([]int32, len(catalog))
	for i, a := range catalog {
		achievementIDs[i] = int(a.ID)
		achievementIDs32[i] = a.ID
	}

	unlocked, err := loadUnlocks(ctx, queries, userID, achievementIDs32)
	if err != nil {
		return ListResponse{}, err
	}
	pins, err := loadPins(ctx, queries, userID, achievementIDs32)
	if err != nil {
		return ListResponse{}, err
	}
	collProgress, err := loadCollectionProgress(ctx, queries, userID)
	if err != nil {
		return ListResponse{}, err
	}
	metrics, err := ComputeMetrics(ctx, queries, userID)
	if err != nil {
		return ListResponse{}, err
	}

	items := make([]ItemResponse, 0, len(catalog))
	for _, a := range catalog {
		achID := int(a.ID)
		var progCur, progTgt *int
		if a.Kind == "collection" {
			if slug := pgconv.TextPtr(a.CollectionSlug); slug != nil {
				if p, ok := collProgress[*slug]; ok {
					progCur, progTgt = &p.rated, &p.total
				}
			}
		} else if metric := pgconv.TextPtr(a.ProgressMetric); metric != nil {
			if target := pgconv.Int4Ptr(a.TargetValue); target != nil {
				v := metrics.valueFor(*metric)
				progCur = &v
				progTgt = target
			}
		}
		var unlockCtx json.RawMessage
		unlockedRow, isUnlocked := unlocked[achID]
		if isUnlocked {
			unlockCtx = unlockedRow.context
		}
		slot, pinned := pins[achID]
		var pinSlot *int
		if pinned {
			slotInt := int(slot)
			pinSlot = &slotInt
		}
		rarityPct := pgconv.NumericPtr(a.RarityPercent)
		item := ItemResponse{
			Slug:               a.Slug,
			Kind:               a.Kind,
			FamilySlug:         pgconv.TextPtr(a.FamilySlug),
			Tier:               pgconv.Int2Ptr(a.Tier),
			Title:              a.Title,
			Description:        pgconv.TextPtr(a.Description),
			IconKey:            pgconv.TextPtr(a.IconKey),
			CollectionSlug:     pgconv.TextPtr(a.CollectionSlug),
			TargetValue:        pgconv.Int4Ptr(a.TargetValue),
			ProgressCurrent:    progCur,
			ProgressTarget:     progTgt,
			ProgressPercent:    progressPercent(progCur, progTgt),
			Unlocked:           isUnlocked,
			UnlockContext:      unlockCtx,
			HoldersCount:       int(a.HoldersCount),
			EligibleUsersCount: int(a.EligibleUsersCount),
			RarityPercent:      rarityPct,
			RarityTier:         RarityTierForPercent(rarityPct),
			IsPinned:           pinned,
			PinSlotIndex:       pinSlot,
			SortOrder:          int(a.SortOrder),
			RarityCalculatedAt: pgconv.TimestamptzPtr(a.RarityCalculatedAt),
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

func loadUnlocks(ctx context.Context, queries *db.Queries, userID uuid.UUID, ids []int32) (map[int]unlockInfo, error) {
	if len(ids) == 0 {
		return map[int]unlockInfo{}, nil
	}
	rows, err := queries.ListUserAchievementsForAchievementIDs(ctx, db.ListUserAchievementsForAchievementIDsParams{
		UserID:  pgconv.UUID(userID),
		Column2: ids,
	})
	if err != nil {
		return nil, err
	}
	out := map[int]unlockInfo{}
	for _, row := range rows {
		var info unlockInfo
		info.unlockedAt = row.UnlockedAt.Time
		if len(row.UnlockContext) > 0 {
			info.context = json.RawMessage(row.UnlockContext)
		}
		out[int(row.AchievementID)] = info
	}
	return out, nil
}

func loadPins(ctx context.Context, queries *db.Queries, userID uuid.UUID, ids []int32) (map[int]int, error) {
	if len(ids) == 0 {
		return map[int]int{}, nil
	}
	rows, err := queries.ListUserAchievementPinsForAchievementIDs(ctx, db.ListUserAchievementPinsForAchievementIDsParams{
		UserID:  pgconv.UUID(userID),
		Column2: ids,
	})
	if err != nil {
		return nil, err
	}
	out := map[int]int{}
	for _, row := range rows {
		out[int(row.AchievementID)] = int(row.SlotIndex)
	}
	return out, nil
}

type collProg struct {
	rated, total int
}

func loadCollectionProgress(ctx context.Context, queries *db.Queries, userID uuid.UUID) (map[string]collProg, error) {
	rows, err := queries.ListCollectionProgressSlugsForUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	out := map[string]collProg{}
	for _, row := range rows {
		out[row.Slug] = collProg{rated: int(row.RatedCount), total: int(row.TotalCount)}
	}
	return out, nil
}
