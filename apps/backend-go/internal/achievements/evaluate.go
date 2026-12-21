package achievements

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// UnlockedAchievement is returned when a new user_achievement row is inserted.
type UnlockedAchievement struct {
	Slug string
}

// Evaluate unlocks every catalog achievement the user has reached (idempotent).
func Evaluate(ctx context.Context, queries *db.Queries, userID uuid.UUID) ([]UnlockedAchievement, error) {
	catalogRows, err := queries.ListAchievementsForEvaluate(ctx)
	if err != nil {
		return nil, err
	}
	if len(catalogRows) == 0 {
		return nil, nil
	}

	unlockedIDs := map[int]struct{}{}
	idRows, err := queries.ListUnlockedAchievementIDsForUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	for _, id := range idRows {
		unlockedIDs[int(id)] = struct{}{}
	}

	metrics, err := ComputeMetrics(ctx, queries, userID)
	if err != nil {
		return nil, err
	}
	collectionProgress, err := loadCollectionProgress(ctx, queries, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var newly []UnlockedAchievement
	uid := pgconv.UUID(userID)
	for _, a := range catalogRows {
		achID := int(a.ID)
		if _, ok := unlockedIDs[achID]; ok {
			continue
		}
		progressMetric := pgconv.TextPtr(a.ProgressMetric)
		targetValue := pgconv.Int4Ptr(a.TargetValue)
		collectionSlug := pgconv.TextPtr(a.CollectionSlug)
		reached, ctxPayload := isReached(a.Kind, progressMetric, targetValue, collectionSlug, metrics, collectionProgress)
		if !reached {
			continue
		}
		var ctxJSON []byte
		if ctxPayload != nil {
			ctxJSON, err = json.Marshal(ctxPayload)
			if err != nil {
				return nil, err
			}
		}
		tag, err := queries.InsertUserAchievementIfAbsent(ctx, db.InsertUserAchievementIfAbsentParams{
			UserID:        uid,
			AchievementID: a.ID,
			UnlockedAt:    pgtype.Timestamptz{Time: now, Valid: true},
			UnlockContext: ctxJSON,
		})
		if err != nil {
			return nil, err
		}
		if tag == 0 {
			continue
		}
		newly = append(newly, UnlockedAchievement{Slug: a.Slug})
	}
	return newly, nil
}

func isReached(
	kind string,
	progressMetric *string,
	targetValue *int,
	collectionSlug *string,
	metrics Metrics,
	collectionProgress map[string]collProg,
) (bool, map[string]any) {
	if kind == "collection" {
		if collectionSlug == nil {
			return false, nil
		}
		p, ok := collectionProgress[*collectionSlug]
		if !ok {
			return false, nil
		}
		return p.total > 0 && p.rated >= p.total, nil
	}
	if progressMetric == nil || targetValue == nil {
		return false, nil
	}
	metric := *progressMetric
	target := *targetValue
	switch metric {
	case "director_marathon_count":
		if metrics.DirectorMarathon.Count >= target {
			c := metrics.DirectorMarathon.Context
			if c == nil {
				c = map[string]any{}
			}
			return true, c
		}
		return false, nil
	case "franchise_marathon_count":
		if metrics.FranchiseMarathon.Count >= target {
			c := metrics.FranchiseMarathon.Context
			if c == nil {
				c = map[string]any{}
			}
			return true, c
		}
		return false, nil
	default:
		return metrics.valueFor(metric) >= target, nil
	}
}
