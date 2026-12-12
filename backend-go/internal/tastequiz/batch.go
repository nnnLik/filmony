package tastequiz

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// KnowledgeBatchItem matches TasteQuizKnowledgeBatchItemResponse.
type KnowledgeBatchItem struct {
	Attempts    int     `json:"attempts"`
	AccuracyPct int     `json:"accuracy_pct"`
	PointsSum   float64 `json:"points_sum"`
}

// BatchKnowledge loads pair progress for guessers of one owner.
func BatchKnowledge(ctx context.Context, pool *pgxpool.Pool, ownerID uuid.UUID, guesserIDs []uuid.UUID) (map[string]KnowledgeBatchItem, error) {
	return batchPairs(ctx, pool, `owner_user_id = $1 AND guesser_user_id = ANY($2)`, ownerID, guesserIDs, true)
}

// BatchKnowledgeAsGuesser loads pair progress for owners the viewer has quizzed.
func BatchKnowledgeAsGuesser(ctx context.Context, pool *pgxpool.Pool, guesserID uuid.UUID, ownerIDs []uuid.UUID) (map[string]KnowledgeBatchItem, error) {
	return batchPairs(ctx, pool, `guesser_user_id = $1 AND owner_user_id = ANY($2)`, guesserID, ownerIDs, false)
}

func batchPairs(ctx context.Context, pool *pgxpool.Pool, where string, anchor uuid.UUID, ids []uuid.UUID, keyIsGuesser bool) (map[string]KnowledgeBatchItem, error) {
	out := map[string]KnowledgeBatchItem{}
	if len(ids) == 0 {
		return out, nil
	}
	q := `SELECT guesser_user_id, owner_user_id, attempts, points_sum FROM taste_quiz_pair_progress WHERE attempts > 0 AND ` + where
	rows, err := pool.Query(ctx, q, anchor, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var guesser, owner uuid.UUID
		var attempts int
		var points float64
		if err := rows.Scan(&guesser, &owner, &attempts, &points); err != nil {
			return nil, err
		}
		key := owner.String()
		if keyIsGuesser {
			key = guesser.String()
		}
		out[key] = KnowledgeBatchItem{
			Attempts:    attempts,
			AccuracyPct: computeAccuracyPct(points, attempts),
			PointsSum:   points,
		}
	}
	return out, rows.Err()
}
