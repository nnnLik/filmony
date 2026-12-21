package achievements

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// Compare returns unlocked achievement diff for viewer vs target.
func Compare(ctx context.Context, queries *db.Queries, viewerID, targetID uuid.UUID) (ComparisonResponse, error) {
	viewer, err := loadCompared(ctx, queries, viewerID)
	if err != nil {
		return ComparisonResponse{}, err
	}
	target, err := loadCompared(ctx, queries, targetID)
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

func loadCompared(ctx context.Context, queries *db.Queries, userID uuid.UUID) (map[string]ComparedItem, error) {
	rows, err := queries.ListComparedAchievementsForUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	out := map[string]ComparedItem{}
	for _, row := range rows {
		item := ComparedItem{
			Slug:               row.Slug,
			Kind:               row.Kind,
			Title:              row.Title,
			Description:        pgconv.TextPtr(row.Description),
			IconKey:            pgconv.TextPtr(row.IconKey),
			UnlockedAt:         row.UnlockedAt.Time.UTC(),
			HoldersCount:       int(row.HoldersCount),
			EligibleUsersCount: int(row.EligibleUsersCount),
			RarityPercent:      pgconv.NumericPtr(row.RarityPercent),
		}
		if len(row.UnlockContext) > 0 {
			item.UnlockContext = json.RawMessage(row.UnlockContext)
		}
		item.RarityTier = RarityTierForPercent(item.RarityPercent)
		out[item.Slug] = item
	}
	return out, nil
}
