package achievements

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// CreateUnlockedItem matches frontend UnlockedAchievement on card create.
type CreateUnlockedItem struct {
	Slug          string          `json:"slug"`
	Kind          string          `json:"kind"`
	Title         string          `json:"title"`
	Description   *string         `json:"description"`
	IconKey       *string         `json:"icon_key"`
	Tier          *int            `json:"tier"`
	FamilySlug    *string         `json:"family_slug"`
	TargetValue   *int            `json:"target_value"`
	UnlockContext json.RawMessage `json:"unlock_context"`
}

// CreateUnlockedFromEvaluation maps freshly unlocked slugs to API items with unlock_context.
func CreateUnlockedFromEvaluation(ctx context.Context, queries *db.Queries, userID uuid.UUID, unlocked []UnlockedAchievement) ([]CreateUnlockedItem, error) {
	if len(unlocked) == 0 {
		return nil, nil
	}
	slugs := make([]string, len(unlocked))
	for i, u := range unlocked {
		slugs[i] = u.Slug
	}
	rows, err := queries.ListAchievementsBySlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	bySlug := map[string]db.ListAchievementsBySlugsRow{}
	for _, row := range rows {
		bySlug[row.Slug] = row
	}
	out := make([]CreateUnlockedItem, 0, len(unlocked))
	uid := pgconv.UUID(userID)
	for _, u := range unlocked {
		cat, ok := bySlug[u.Slug]
		if !ok {
			continue
		}
		var unlockCtx json.RawMessage
		notifyRow, err := queries.GetUserAchievementNotifyRowBySlug(ctx, db.GetUserAchievementNotifyRowBySlugParams{
			UserID: uid,
			Slug:   u.Slug,
		})
		if err == nil && len(notifyRow.UnlockContext) > 0 {
			unlockCtx = json.RawMessage(notifyRow.UnlockContext)
		}
		out = append(out, CreateUnlockedItem{
			Slug:          cat.Slug,
			Kind:          cat.Kind,
			Title:         cat.Title,
			Description:   pgconv.TextPtr(cat.Description),
			IconKey:       pgconv.TextPtr(cat.IconKey),
			Tier:          pgconv.Int2Ptr(cat.Tier),
			FamilySlug:    pgconv.TextPtr(cat.FamilySlug),
			TargetValue:   pgconv.Int4Ptr(cat.TargetValue),
			UnlockContext: unlockCtx,
		})
	}
	return out, nil
}
