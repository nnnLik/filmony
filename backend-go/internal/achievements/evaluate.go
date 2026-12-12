package achievements

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UnlockedAchievement is returned when a new user_achievement row is inserted.
type UnlockedAchievement struct {
	Slug string
}

// Evaluate unlocks every catalog achievement the user has reached (idempotent).
func Evaluate(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]UnlockedAchievement, error) {
	achRows, err := pool.Query(ctx, `
SELECT id, slug, kind, progress_metric, target_value, collection_slug
FROM achievement`)
	if err != nil {
		return nil, err
	}
	defer achRows.Close()

	type ach struct {
		id             int
		slug           string
		kind           string
		progressMetric *string
		targetValue    *int
		collectionSlug *string
	}
	var catalog []ach
	for achRows.Next() {
		var a ach
		if err := achRows.Scan(&a.id, &a.slug, &a.kind, &a.progressMetric, &a.targetValue, &a.collectionSlug); err != nil {
			return nil, err
		}
		catalog = append(catalog, a)
	}
	if err := achRows.Err(); err != nil {
		return nil, err
	}
	if len(catalog) == 0 {
		return nil, nil
	}

	unlockedIDs := map[int]struct{}{}
	idRows, err := pool.Query(ctx, `SELECT achievement_id FROM user_achievement WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer idRows.Close()
	for idRows.Next() {
		var id int
		if err := idRows.Scan(&id); err != nil {
			return nil, err
		}
		unlockedIDs[id] = struct{}{}
	}
	if err := idRows.Err(); err != nil {
		return nil, err
	}

	metrics, err := ComputeMetrics(ctx, pool, userID)
	if err != nil {
		return nil, err
	}
	collectionProgress, err := loadCollectionProgress(ctx, pool, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var newly []UnlockedAchievement
	for _, a := range catalog {
		if _, ok := unlockedIDs[a.id]; ok {
			continue
		}
		reached, ctxPayload := isReached(a.kind, a.progressMetric, a.targetValue, a.collectionSlug, metrics, collectionProgress)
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
		tag, err := pool.Exec(ctx, `
INSERT INTO user_achievement (user_id, achievement_id, unlocked_at, unlock_context)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, achievement_id) DO NOTHING`,
			userID, a.id, now, ctxJSON)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		newly = append(newly, UnlockedAchievement{Slug: a.slug})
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
