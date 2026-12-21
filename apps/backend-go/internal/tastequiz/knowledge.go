package tastequiz

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// KnowledgeDirection for list_knowledge query.
type KnowledgeDirection string

const (
	KnowledgeToThem KnowledgeDirection = "to_them"
	KnowledgeToMe   KnowledgeDirection = "to_me"
)

// KnowledgeItem mirrors TasteQuizKnowledgeItemResponse.
type KnowledgeItem struct {
	UserID      uuid.UUID `json:"user_id"`
	ProfileSlug string    `json:"profile_slug"`
	DisplayName *string   `json:"display_name"`
	AvatarURL   *string   `json:"avatar_url"`
	PointsSum   float64   `json:"points_sum"`
	Attempts    int       `json:"attempts"`
	AccuracyPct int       `json:"accuracy_pct"`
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
func ListKnowledge(ctx context.Context, queries *db.Queries, viewerID uuid.UUID, direction KnowledgeDirection, cursor *string, limit int) (KnowledgeListResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	fetchLimit := int32(limit + 1)
	viewerPG := pgUUID(viewerID)

	var items []KnowledgeItem
	var qerr error

	useCursor := false
	var acc int
	var pts float64
	var uid uuid.UUID
	if cursor != nil && *cursor != "" {
		if a, p, u, ok := decodeKnowledgeCursor(*cursor); ok {
			useCursor = true
			acc, pts, uid = a, p, u
		}
	}

	switch direction {
	case KnowledgeToMe:
		if useCursor {
			var rows []db.ListTasteQuizKnowledgeToMeAfterCursorRow
			rows, qerr = queries.ListTasteQuizKnowledgeToMeAfterCursor(ctx, db.ListTasteQuizKnowledgeToMeAfterCursorParams{
				OwnerUserID: viewerPG,
				PointsSum:   float64(acc),
				PointsSum_2: pts,
				ID:          pgUUID(uid),
				Limit:       fetchLimit,
			})
			if qerr == nil {
				items = knowledgeItemsFromToMeAfterCursor(rows)
			}
		} else {
			var rows []db.ListTasteQuizKnowledgeToMeRow
			rows, qerr = queries.ListTasteQuizKnowledgeToMe(ctx, db.ListTasteQuizKnowledgeToMeParams{
				OwnerUserID: viewerPG,
				Limit:       fetchLimit,
			})
			if qerr == nil {
				items = knowledgeItemsFromToMe(rows)
			}
		}
	default:
		if useCursor {
			var rows []db.ListTasteQuizKnowledgeToThemAfterCursorRow
			rows, qerr = queries.ListTasteQuizKnowledgeToThemAfterCursor(ctx, db.ListTasteQuizKnowledgeToThemAfterCursorParams{
				GuesserUserID: viewerPG,
				PointsSum:     float64(acc),
				PointsSum_2:   pts,
				ID:            pgUUID(uid),
				Limit:         fetchLimit,
			})
			if qerr == nil {
				items = knowledgeItemsFromToThemAfterCursor(rows)
			}
		} else {
			var rows []db.ListTasteQuizKnowledgeToThemRow
			rows, qerr = queries.ListTasteQuizKnowledgeToThem(ctx, db.ListTasteQuizKnowledgeToThemParams{
				GuesserUserID: viewerPG,
				Limit:         fetchLimit,
			})
			if qerr == nil {
				items = knowledgeItemsFromToThem(rows)
			}
		}
	}
	if qerr != nil {
		return KnowledgeListResponse{}, qerr
	}
	return paginateKnowledgeItems(items, limit), nil
}

func paginateKnowledgeItems(items []KnowledgeItem, limit int) KnowledgeListResponse {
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
	return KnowledgeListResponse{Items: items, NextCursor: next}
}

func mapKnowledgeItem(pointsSum float64, attempts int32, id pgtype.UUID, slug string, display, photo pgtype.Text) KnowledgeItem {
	return KnowledgeItem{
		UserID:      fromPgUUID(id),
		ProfileSlug: slug,
		DisplayName: textPtr(display),
		AvatarURL:   textPtr(photo),
		PointsSum:   pointsSum,
		Attempts:    int(attempts),
		AccuracyPct: computeAccuracyPct(pointsSum, int(attempts)),
	}
}

func knowledgeItemsFromToThem(rows []db.ListTasteQuizKnowledgeToThemRow) []KnowledgeItem {
	items := make([]KnowledgeItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapKnowledgeItem(r.PointsSum, r.Attempts, r.ID, r.ProfileSlug, r.DisplayName, r.PhotoUrl))
	}
	return items
}

func knowledgeItemsFromToThemAfterCursor(rows []db.ListTasteQuizKnowledgeToThemAfterCursorRow) []KnowledgeItem {
	items := make([]KnowledgeItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapKnowledgeItem(r.PointsSum, r.Attempts, r.ID, r.ProfileSlug, r.DisplayName, r.PhotoUrl))
	}
	return items
}

func knowledgeItemsFromToMe(rows []db.ListTasteQuizKnowledgeToMeRow) []KnowledgeItem {
	items := make([]KnowledgeItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapKnowledgeItem(r.PointsSum, r.Attempts, r.ID, r.ProfileSlug, r.DisplayName, r.PhotoUrl))
	}
	return items
}

func knowledgeItemsFromToMeAfterCursor(rows []db.ListTasteQuizKnowledgeToMeAfterCursorRow) []KnowledgeItem {
	items := make([]KnowledgeItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapKnowledgeItem(r.PointsSum, r.Attempts, r.ID, r.ProfileSlug, r.DisplayName, r.PhotoUrl))
	}
	return items
}
