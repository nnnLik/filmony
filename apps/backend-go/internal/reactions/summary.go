package reactions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
	rows, err := pool.Query(ctx, `
SELECT ur.target_id, ur.reaction_type_id, COUNT(*)::int,
       COALESCE(rt.image_url, ''), COALESCE(rt.asset_key, ''),
       COALESCE(BOOL_OR(ur.user_id = $3), false)
FROM user_reaction ur
LEFT JOIN reaction_type rt ON rt.id = ur.reaction_type_id
WHERE ur.target_kind = ANY($1) AND ur.target_id = ANY($2)
GROUP BY ur.target_id, ur.reaction_type_id, rt.image_url, rt.asset_key
ORDER BY ur.target_id, COUNT(*) DESC`, kinds, ids, viewer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tid, rtid, n int
		var image, asset string
		var mine bool
		if err := rows.Scan(&tid, &rtid, &n, &image, &asset, &mine); err != nil {
			return nil, err
		}
		s := out[tid]
		s.Counts = append(s.Counts, Count{
			ReactionTypeID: rtid, Count: n, ImageURL: image, AssetKey: asset, Reactors: []any{},
		})
		if mine {
			s.MyReactionTypeIDs = append(s.MyReactionTypeIDs, rtid)
		}
		s = s.WithResolvedImageURLs()
		out[tid] = s
	}
	return out, rows.Err()
}
