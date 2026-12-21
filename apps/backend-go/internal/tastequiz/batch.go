package tastequiz

import (
	"context"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// KnowledgeBatchItem matches TasteQuizKnowledgeBatchItemResponse.
type KnowledgeBatchItem struct {
	Attempts    int     `json:"attempts"`
	AccuracyPct int     `json:"accuracy_pct"`
	PointsSum   float64 `json:"points_sum"`
}

// BatchKnowledge loads pair progress for guessers of one owner.
func BatchKnowledge(ctx context.Context, queries *db.Queries, ownerID uuid.UUID, guesserIDs []uuid.UUID) (map[string]KnowledgeBatchItem, error) {
	return batchPairsForOwner(ctx, queries, ownerID, guesserIDs, true)
}

// BatchKnowledgeAsGuesser loads pair progress for owners the viewer has quizzed.
func BatchKnowledgeAsGuesser(ctx context.Context, queries *db.Queries, guesserID uuid.UUID, ownerIDs []uuid.UUID) (map[string]KnowledgeBatchItem, error) {
	return batchPairsForGuesser(ctx, queries, guesserID, ownerIDs, false)
}

func batchPairsForOwner(ctx context.Context, queries *db.Queries, ownerID uuid.UUID, guesserIDs []uuid.UUID, keyIsGuesser bool) (map[string]KnowledgeBatchItem, error) {
	out := map[string]KnowledgeBatchItem{}
	if len(guesserIDs) == 0 {
		return out, nil
	}
	rows, err := queries.ListTasteQuizPairProgressForOwnerGuessers(ctx, db.ListTasteQuizPairProgressForOwnerGuessersParams{
		OwnerUserID: pgUUID(ownerID),
		Column2:     pgUUIDs(guesserIDs),
	})
	if err != nil {
		return nil, err
	}
	return mapBatchRows(rows, keyIsGuesser), nil
}

func batchPairsForGuesser(ctx context.Context, queries *db.Queries, guesserID uuid.UUID, ownerIDs []uuid.UUID, keyIsGuesser bool) (map[string]KnowledgeBatchItem, error) {
	out := map[string]KnowledgeBatchItem{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	rows, err := queries.ListTasteQuizPairProgressForGuesserOwners(ctx, db.ListTasteQuizPairProgressForGuesserOwnersParams{
		GuesserUserID: pgUUID(guesserID),
		Column2:       pgUUIDs(ownerIDs),
	})
	if err != nil {
		return nil, err
	}
	return mapBatchRowsGuesser(rows, keyIsGuesser), nil
}

func mapBatchRows(rows []db.ListTasteQuizPairProgressForOwnerGuessersRow, keyIsGuesser bool) map[string]KnowledgeBatchItem {
	out := map[string]KnowledgeBatchItem{}
	for _, r := range rows {
		key := fromPgUUID(r.OwnerUserID).String()
		if keyIsGuesser {
			key = fromPgUUID(r.GuesserUserID).String()
		}
		out[key] = KnowledgeBatchItem{
			Attempts:    int(r.Attempts),
			AccuracyPct: computeAccuracyPct(r.PointsSum, int(r.Attempts)),
			PointsSum:   r.PointsSum,
		}
	}
	return out
}

func mapBatchRowsGuesser(rows []db.ListTasteQuizPairProgressForGuesserOwnersRow, keyIsGuesser bool) map[string]KnowledgeBatchItem {
	out := map[string]KnowledgeBatchItem{}
	for _, r := range rows {
		key := fromPgUUID(r.OwnerUserID).String()
		if keyIsGuesser {
			key = fromPgUUID(r.GuesserUserID).String()
		}
		out[key] = KnowledgeBatchItem{
			Attempts:    int(r.Attempts),
			AccuracyPct: computeAccuracyPct(r.PointsSum, int(r.Attempts)),
			PointsSum:   r.PointsSum,
		}
	}
	return out
}
