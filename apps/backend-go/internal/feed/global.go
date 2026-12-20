package feed

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/medianews"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GlobalKind mirrors GlobalFeedKind.
type GlobalKind string

const (
	KindAll      GlobalKind = "all"
	KindPosts    GlobalKind = "posts"
	KindCards    GlobalKind = "cards"
	KindNotSeen  GlobalKind = "not_seen"
	KindNews     GlobalKind = "news"
	cursorPrefix            = "gf1."
)

// ListGlobal serves GET /api/feed/global.
func ListGlobal(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	kind GlobalKind,
	cursor *string,
	limit int,
	excludeOwn bool,
	feedHeadVersion int,
) (cards.FeedPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if kind == "" {
		kind = KindAll
	}
	entries, err := fetchGlobalEntries(ctx, pool, viewerID, kind, excludeOwn, limit+1, cursor)
	if err != nil {
		return cards.FeedPage{}, err
	}
	hasMore := len(entries) > limit
	if hasMore {
		entries = entries[:limit]
	}
	cardIDs := make([]int, 0)
	postIDs := make([]int, 0)
	newsIDs := make([]int, 0)
	for _, e := range entries {
		switch e.kind {
		case "card":
			cardIDs = append(cardIDs, e.id)
		case "news":
			newsIDs = append(newsIDs, e.id)
		default:
			postIDs = append(postIDs, e.id)
		}
	}
	cardItems, err := cards.HydrateGlobalCards(ctx, pool, viewerID, cardIDs)
	if err != nil {
		return cards.FeedPage{}, err
	}
	postItems, err := cards.HydrateGlobalPosts(ctx, pool, viewerID, postIDs)
	if err != nil {
		return cards.FeedPage{}, err
	}
	newsItems, err := medianews.HydrateClusters(ctx, pool, viewerID, newsIDs)
	if err != nil {
		return cards.FeedPage{}, err
	}
	cardByID := map[int]cards.FeedPageItem{}
	for _, it := range cardItems {
		if id, ok := it["id"].(int); ok {
			cardByID[id] = it
		}
	}
	postByID := map[int]cards.FeedPageItem{}
	for _, it := range postItems {
		if id, ok := it["id"].(int); ok {
			postByID[id] = it
		}
	}
	newsByID := map[int]cards.FeedPageItem{}
	for _, it := range newsItems {
		if id, ok := it["id"].(int); ok {
			newsByID[id] = it
		}
	}
	out := make([]cards.FeedPageItem, 0, len(entries))
	for _, e := range entries {
		switch e.kind {
		case "card":
			if it, ok := cardByID[e.id]; ok {
				out = append(out, it)
			}
		case "news":
			if it, ok := newsByID[e.id]; ok {
				out = append(out, it)
			}
		default:
			if it, ok := postByID[e.id]; ok {
				out = append(out, it)
			}
		}
	}
	var next *string
	if hasMore && len(entries) > 0 {
		last := entries[len(entries)-1]
		cur := encodeGlobalCursor(last.sortAt, last.rank, last.id)
		next = &cur
	}
	if out == nil {
		out = []cards.FeedPageItem{}
	}
	return cards.FeedPage{Items: out, NextCursor: next, FeedHeadVersion: feedHeadVersion}, nil
}

type globalEntry struct {
	kind   string
	id     int
	sortAt time.Time
	rank   int
}

func fetchGlobalEntries(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, kind GlobalKind, excludeOwn bool, limit int, cursor *string) ([]globalEntry, error) {
	cur := decodeGlobalCursor(cursor)
	cardBranch := `
SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
       date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') AS sort_at
FROM user_card uc
WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL`
	postBranch := `
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       date_trunc('second', fp.created_at AT TIME ZONE 'UTC') AS sort_at
FROM feed_post fp
WHERE 1=1`
	newsBranch := `
SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
       date_trunc('second', c.sort_at AT TIME ZONE 'UTC') AS sort_at
FROM media_news_cluster c
WHERE 1=1`
	args := []any{}
	argn := 1
	if excludeOwn && kind != KindNews {
		cardBranch += fmt.Sprintf(` AND uc.user_id != $%d`, argn)
		postBranch += fmt.Sprintf(` AND fp.user_id != $%d`, argn)
		args = append(args, viewerID)
		argn++
	}
	var union string
	switch kind {
	case KindCards:
		union = cardBranch
	case KindPosts:
		union = postBranch
	case KindNews:
		union = newsBranch
	case KindNotSeen:
		union = cardBranch + fmt.Sprintf(`
  AND (uc.film_id IS NOT NULL OR uc.catalog_item_id IS NOT NULL)
  AND NOT EXISTS (
    SELECT 1 FROM user_card v
    WHERE v.user_id = $%d AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
      AND (
        (uc.film_id IS NOT NULL AND v.film_id = uc.film_id)
        OR (uc.film_id IS NULL AND uc.catalog_item_id IS NOT NULL AND v.catalog_item_id = uc.catalog_item_id)
      )
  )`, argn)
		args = append(args, viewerID)
		argn++
		union += ` UNION ALL ` + postBranch + fmt.Sprintf(`
 AND fp.referenced_card_id IS NOT NULL
 AND EXISTS (SELECT 1 FROM user_card ref WHERE ref.id = fp.referenced_card_id
   AND (ref.film_id IS NOT NULL OR ref.catalog_item_id IS NOT NULL)
   AND NOT EXISTS (
     SELECT 1 FROM user_card v
     WHERE v.user_id = $%d AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
       AND (
         (ref.film_id IS NOT NULL AND v.film_id = ref.film_id)
         OR (ref.film_id IS NULL AND ref.catalog_item_id IS NOT NULL AND v.catalog_item_id = ref.catalog_item_id)
       )
   )
 )`, argn)
		args = append(args, viewerID)
		argn++
		union += ` UNION ALL ` + newsBranch
	default:
		union = cardBranch + ` UNION ALL ` + postBranch + ` UNION ALL ` + newsBranch
	}
	q := `WITH u AS (` + union + `) SELECT kind, kind_rank, eid, sort_at FROM u WHERE 1=1`
	if cur != nil {
		q += fmt.Sprintf(`
  AND (
    sort_at < $%d
    OR (sort_at = $%d AND kind_rank < $%d)
    OR (sort_at = $%d AND kind_rank = $%d AND eid < $%d)
  )`, argn, argn, argn+1, argn, argn+1, argn+2)
		args = append(args, cur.sortAt, cur.rank, cur.id)
	}
	q += fmt.Sprintf(` ORDER BY sort_at DESC, kind_rank DESC, eid DESC LIMIT %d`, limit)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []globalEntry
	for rows.Next() {
		var e globalEntry
		if err := rows.Scan(&e.kind, &e.rank, &e.id, &e.sortAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func encodeGlobalCursor(sortAt time.Time, rank, id int) string {
	payload, _ := json.Marshal(map[string]any{
		"v": 1, "t": sortAt.UTC().Format(time.RFC3339), "kr": rank, "id": id,
	})
	return cursorPrefix + base64.RawURLEncoding.EncodeToString(payload)
}

func decodeGlobalCursor(cursor *string) *globalEntry {
	if cursor == nil || *cursor == "" {
		return nil
	}
	s := *cursor
	if len(s) < len(cursorPrefix) || s[:len(cursorPrefix)] != cursorPrefix {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s[len(cursorPrefix):])
	if err != nil {
		return nil
	}
	var data map[string]any
	if json.Unmarshal(raw, &data) != nil {
		return nil
	}
	ts, _ := data["t"].(string)
	krF, _ := data["kr"].(float64)
	idF, _ := data["id"].(float64)
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return nil
	}
	return &globalEntry{sortAt: t.UTC(), rank: int(krF), id: int(idF)}
}
