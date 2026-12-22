package reactions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// Count is one reaction type on a target.
type Count struct {
	ReactionTypeID int    `json:"reaction_type_id"`
	Count          int    `json:"count"`
	ImageURL       string `json:"image_url"`
	AssetKey       string `json:"asset_key"`
	Reactors       []any  `json:"reactors"`
}

// Summary matches ReactionTargetSummary.
type Summary struct {
	Counts            []Count `json:"counts"`
	MyReactionTypeIDs []int   `json:"my_reaction_type_ids"`
}

// targetKindsForLoad maps API kinds and legacy DB rows used in older workers.
func targetKindsForLoad(targetKind string) []string {
	switch targetKind {
	case "movie_card", "card":
		return []string{"movie_card", "card"}
	case "movie_card_comment", "card_comment":
		return []string{"movie_card_comment", "card_comment"}
	default:
		return []string{targetKind}
	}
}

// Load groups reactions for one target kind.
func Load(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, targetKind string, ids []int) (map[int]Summary, error) {
	out := map[int]Summary{}
	for _, id := range ids {
		out[id] = Summary{Counts: []Count{}, MyReactionTypeIDs: []int{}}
	}
	if len(ids) == 0 {
		return out, nil
	}
	kinds := targetKindsForLoad(targetKind)
	targetIDs, err := safeint.Int32s(ids)
	if err != nil {
		return nil, err
	}
	sqlRows, err := db.New(pool).ListReactionSummaryByTargets(ctx, db.ListReactionSummaryByTargetsParams{
		ViewerID:    pgUUID(viewer),
		TargetKinds: kinds,
		TargetIds:   targetIDs,
	})
	if err != nil {
		return nil, err
	}
	for _, row := range sqlRows {
		tid := int(row.TargetID)
		rtid := int(row.ReactionTypeID)
		n := int(row.ReactionCount)
		s := out[tid]
		s.Counts = append(s.Counts, Count{
			ReactionTypeID: rtid, Count: n, ImageURL: row.ImageUrl, AssetKey: row.AssetKey, Reactors: []any{},
		})
		if row.Mine {
			s.MyReactionTypeIDs = append(s.MyReactionTypeIDs, rtid)
		}
		s = s.WithResolvedImageURLs()
		out[tid] = s
	}
	return out, nil
}
