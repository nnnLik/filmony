package tastequiz

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// KnowledgeDirection for list_knowledge query.
type KnowledgeDirection string

const (
	KnowledgeToThem KnowledgeDirection = "to_them"
	KnowledgeToMe   KnowledgeDirection = "to_me"
)

// KnowledgeItem mirrors TasteQuizKnowledgeItemResponse.
type KnowledgeItem struct {
	UserID       uuid.UUID `json:"user_id"`
	ProfileSlug  string    `json:"profile_slug"`
	DisplayName  *string   `json:"display_name"`
	AvatarURL    *string   `json:"avatar_url"`
	PointsSum    float64   `json:"points_sum"`
	Attempts     int       `json:"attempts"`
	AccuracyPct  int       `json:"accuracy_pct"`
}

// KnowledgeListResponse mirrors TasteQuizKnowledgeListResponse.
type KnowledgeListResponse struct {
	Items      []KnowledgeItem `json:"items"`
	NextCursor *string         `json:"next_cursor"`
}

func computeAccuracyPct(pointsSum float64, attempts int) int {
	if attempts <= 0 {
		return 0
	}
	return int(100*pointsSum/float64(attempts) + 0.5)
}

func decodeKnowledgeCursor(cur string) (accuracy int, points float64, userID uuid.UUID, ok bool) {
	parts := strings.Split(cur, ":")
	if len(parts) != 3 {
		return 0, 0, uuid.Nil, false
	}
	var acc int
	var pts float64
	if _, err := fmt.Sscanf(parts[0]+" "+parts[1], "%d %f", &acc, &pts); err != nil {
		return 0, 0, uuid.Nil, false
	}
	id, err := uuid.Parse(parts[2])
	if err != nil {
		return 0, 0, uuid.Nil, false
	}
	return acc, pts, id, true
}

func encodeKnowledgeCursor(accuracy int, points float64, userID uuid.UUID) string {
	return fmt.Sprintf("%d:%g:%s", accuracy, points, userID.String())
}

// ListKnowledge lists pair progress edges for stats.
func ListKnowledge(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, direction KnowledgeDirection, cursor *string, limit int) (KnowledgeListResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	joinUserCol := "p.owner_user_id"
	if direction == KnowledgeToMe {
		joinUserCol = "p.guesser_user_id"
	}
	where := `WHERE p.attempts > 0`
	args := []any{}
	argn := 1
	if direction == KnowledgeToThem {
		where += fmt.Sprintf(` AND p.guesser_user_id = $%d`, argn)
		args = append(args, viewerID)
		argn++
	} else {
		where += fmt.Sprintf(` AND p.owner_user_id = $%d`, argn)
		args = append(args, viewerID)
		argn++
	}
	if cursor != nil && *cursor != "" {
		if acc, pts, uid, ok := decodeKnowledgeCursor(*cursor); ok {
			where += fmt.Sprintf(` AND (
  (p.points_sum * 100.0 / p.attempts) < $%d OR
  ((p.points_sum * 100.0 / p.attempts) = $%d AND p.points_sum < $%d) OR
  ((p.points_sum * 100.0 / p.attempts) = $%d AND p.points_sum = $%d AND u.id < $%d)
)`, argn, argn, argn+1, argn, argn+1, argn+2)
			args = append(args, acc, pts, uid)
			argn += 3
		}
	}
	args = append(args, limit+1)
	q := fmt.Sprintf(`
SELECT p.points_sum, p.attempts, u.id, u.profile_slug, u.display_name, u.photo_url
FROM taste_quiz_pair_progress p
JOIN "user" u ON u.id = %s
%s
ORDER BY (p.points_sum * 100.0 / p.attempts) DESC, p.points_sum DESC, u.id DESC
LIMIT $%d`, joinUserCol, where, argn)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return KnowledgeListResponse{}, err
	}
	defer rows.Close()

	var items []KnowledgeItem
	for rows.Next() {
		var it KnowledgeItem
		if err := rows.Scan(&it.PointsSum, &it.Attempts, &it.UserID, &it.ProfileSlug, &it.DisplayName, &it.AvatarURL); err != nil {
			return KnowledgeListResponse{}, err
		}
		it.AccuracyPct = computeAccuracyPct(it.PointsSum, it.Attempts)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return KnowledgeListResponse{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if items == nil {
		items = []KnowledgeItem{}
	}
	var next *string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cur := encodeKnowledgeCursor(last.AccuracyPct, last.PointsSum, last.UserID)
		next = &cur
	}
	return KnowledgeListResponse{Items: items, NextCursor: next}, nil
}