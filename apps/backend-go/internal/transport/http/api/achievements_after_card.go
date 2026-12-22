package api

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/jobs"
)

func (d *Deps) afterMeaningfulRatedCardChange(ctx context.Context, userID uuid.UUID, filmID *int) []achievements.UnlockedAchievement {
	if filmID == nil || d.DB == nil || d.DB.Pool == nil {
		return nil
	}
	_ = collections.RefreshProgressForFilm(ctx, d.DB.Queries, userID, *filmID, false)
	unlocked, err := achievements.Evaluate(ctx, d.DB.Queries, userID)
	if err != nil || len(unlocked) == 0 {
		return nil
	}
	slugs := make([]string, len(unlocked))
	for i, u := range unlocked {
		slugs[i] = u.Slug
	}
	raw, _ := json.Marshal(slugs)
	d.enqueue(ctx, jobs.TypeAchievementsNotifyUnlocked, map[string]any{
		"user_id":                userID.String(),
		"achievement_slugs_json": string(raw),
	})
	return unlocked
}
