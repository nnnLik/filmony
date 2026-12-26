package feed

import (
	"context"
	"encoding/base64"
	"encoding/json"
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
	excludeNews bool,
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
	entries, err := fetchGlobalEntries(ctx, pool, viewerID, kind, excludeOwn, excludeNews, limit+1, cursor)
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
