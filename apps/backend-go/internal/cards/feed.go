package cards

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/feedposts"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

// FeedMode for GET /api/cards/feed.
type FeedMode string

const (
	FeedModeDefault      FeedMode = "default"
	FeedModeFollowing    FeedMode = "following"
	FeedModeFollowers    FeedMode = "followers"
	cursorPrefixPersonal          = "pf1."
)

type mergedEntry struct {
	Kind   string // card | post
	ID     int
	SortAt time.Time
	Rank   int
}

// ListPersonalFeed serves GET /api/cards/feed (simplified merge vs Python multi-stream).
func ListPersonalFeed(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, cursor *string, limit int, mode FeedMode) (FeedPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if mode == "" {
		mode = FeedModeDefault
	}
	excludeOwnMovies := mode == FeedModeFollowing || mode == FeedModeFollowers
	entries, err := fetchMergedEntries(ctx, pool, viewerID, excludeOwnMovies, limit+1, cursor)
	if err != nil {
		return FeedPage{}, err
	}
	hasMore := len(entries) > limit
	if hasMore {
		entries = entries[:limit]
	}
	cardIDs := make([]int, 0)
	postIDs := make([]int, 0)
	for _, e := range entries {
		if e.Kind == "card" {
			cardIDs = append(cardIDs, e.ID)
		} else {
			postIDs = append(postIDs, e.ID)
		}
	}
	cardItems, err := hydrateFeedCards(ctx, pool, viewerID, cardIDs, "subscriptions")
	if err != nil {
		return FeedPage{}, err
	}
	postItems, err := hydrateFeedPosts(ctx, pool, viewerID, postIDs, "feed_posts")
	if err != nil {
		return FeedPage{}, err
	}
	cardByID := map[int]FeedPageItem{}
	for _, it := range cardItems {
		if id, ok := it["id"].(int); ok {
			cardByID[id] = it
		}
	}
	postByID := map[int]FeedPageItem{}
	for _, it := range postItems {
		if id, ok := it["id"].(int); ok {
			postByID[id] = it
		}
	}
	out := make([]FeedPageItem, 0, len(entries))
	for _, e := range entries {
		if e.Kind == "card" {
			if it, ok := cardByID[e.ID]; ok {
				out = append(out, it)
			}
		} else if it, ok := postByID[e.ID]; ok {
			out = append(out, it)
		}
	}
	var next *string
	if hasMore && len(entries) > 0 {
		last := entries[len(entries)-1]
		cur := encodePersonalCursor(last.SortAt, last.Rank, last.ID)
		next = &cur
	}
	if out == nil {
		out = []FeedPageItem{}
	}
	return FeedPage{Items: out, NextCursor: next, FeedHeadVersion: 0}, nil
}

func fetchMergedEntries(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, excludeOwnMovies bool, limit int, cursor *string) ([]mergedEntry, error) {
	cur := decodePersonalCursor(cursor)
	cardFilter := `uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL`
	args := []any{viewerID}
	cardFilter += ` AND (
  uc.user_id = $1
  OR EXISTS (
    SELECT 1 FROM user_subscription us
    WHERE us.follower_user_id = $1 AND us.following_user_id = uc.user_id
  )
)`
	if excludeOwnMovies {
		cardFilter += ` AND uc.user_id != $1`
	}

	q := fmt.Sprintf(`
		WITH u AS (
		  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
		         date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') AS sort_at
		  FROM user_card uc
		  WHERE %s
		  UNION ALL
		  SELECT 'post', 1, fp.id, date_trunc('second', fp.created_at AT TIME ZONE 'UTC')
		  FROM feed_post fp
		)
		SELECT kind, kind_rank, eid, sort_at FROM u
		WHERE 1=1`,
		cardFilter,
	)

	n := len(args) + 1
	if cur != nil {
		q += fmt.Sprintf(`
  AND (
    sort_at < $%d
    OR (sort_at = $%d AND kind_rank < $%d)
    OR (sort_at = $%d AND kind_rank = $%d AND eid < $%d)
  )`, n, n, n+1, n, n+1, n+2)
		args = append(args, cur.SortAt, cur.Rank, cur.ID)
	}

	q += fmt.Sprintf(` ORDER BY sort_at DESC, kind_rank DESC, eid DESC LIMIT %d`, limit)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []mergedEntry
	for rows.Next() {
		var e mergedEntry
		if err := rows.Scan(&e.Kind, &e.Rank, &e.ID, &e.SortAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func hydrateFeedCards(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, ids []int, feedSource string) ([]FeedPageItem, error) {
	queries := db.New(pool)
	rows, err := loadRowsByIDs(ctx, queries, ids)
	if err != nil {
		return nil, err
	}
	catIDs := make([]int, 0, len(rows))
	cardIDs := make([]int, 0, len(rows))
	for _, r := range rows {
		catIDs = append(catIDs, r.catID)
		cardIDs = append(cardIDs, r.id)
	}
	catNames, err := loadCategoryNames(ctx, queries, catIDs)
	if err != nil {
		return nil, err
	}
	tagsByCard, err := loadTagsForCards(ctx, queries, cardIDs)
	if err != nil {
		return nil, err
	}
	counts, err := commentCounts(ctx, pool, cardIDs)
	if err != nil {
		return nil, err
	}
	sums, err := reactions.Load(ctx, pool, viewer, "movie_card", cardIDs)
	if err != nil {
		return nil, err
	}
	out := make([]FeedPageItem, 0, len(rows))
	for _, r := range rows {
		src := feedSource
		if r.userID == viewer {
			src = "own"
		} else if feedSource == "subscriptions" {
			src = "discovery"
		}
		item := rowToFeedCard(r, catNames[r.catID], tagsByCard[r.id], src, counts[r.id])
		if s, ok := sums[r.id]; ok {
			item["reactions"] = s
		}
		out = append(out, item)
	}
	EnrichFeedCardPalettes(ctx, pool, queries, rows, out)
	return out, nil
}

func commentCounts(ctx context.Context, pool *pgxpool.Pool, cardIDs []int) (map[int]int, error) {
	if len(cardIDs) == 0 {
		return map[int]int{}, nil
	}
	ids := make([]int32, len(cardIDs))
	for i, id := range cardIDs {
		ids[i] = int32(id)
	}
	rows, err := db.New(pool).CountCardCommentsByCardIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[int]int{}
	for _, row := range rows {
		out[int(row.CardID)] = int(row.Column2)
	}
	return out, nil
}

func feedPostCommentCounts(ctx context.Context, pool *pgxpool.Pool, postIDs []int) (map[int]int, error) {
	if len(postIDs) == 0 {
		return map[int]int{}, nil
	}
	ids := make([]int32, len(postIDs))
	for i, id := range postIDs {
		ids[i] = int32(id)
	}
	rows, err := db.New(pool).CountFeedPostCommentsByPostIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[int]int{}
	for _, row := range rows {
		out[int(row.FeedPostID)] = int(row.Column2)
	}
	return out, nil
}

func hydrateFeedPosts(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, ids []int, feedSource string) ([]FeedPageItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	commentCounts, err := feedPostCommentCounts(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	postIDs := make([]int32, len(ids))
	for i, id := range ids {
		postIDs[i] = int32(id)
	}
	sqlRows, err := db.New(pool).ListFeedPostsForCardFeedByIDs(ctx, postIDs)
	if err != nil {
		return nil, err
	}
	byID := map[int]FeedPageItem{}
	order := make([]FeedPageItem, 0)
	for _, row := range sqlRows {
		id := int(row.ID)
		userID := pgconv.FromUUID(row.UserID)
		body := row.Body
		img := pgconv.TextPtr(row.ImageUrl)
		refCard := pgconv.Int4Ptr(row.ReferencedCardID)
		sourceComment := pgconv.Int4Ptr(row.SourceCommentID)
		created := row.CreatedAt.Time.UTC()
		if !row.CreatedAt.Valid {
			created = time.Time{}
		}
		author := CommentAuthor{
			ID:          userID,
			ProfileSlug: row.ProfileSlug,
			Username:    pgconv.TextPtr(row.Username),
			FirstName:   pgconv.TextPtr(row.FirstName),
			LastName:    pgconv.TextPtr(row.LastName),
			PhotoURL:    pgconv.TextPtr(row.PhotoUrl),
			DisplayName: pgconv.TextPtr(row.DisplayName),
		}
		var refMovie *int
		if refCard != nil {
			refMovie = refCard
		}
		src := feedSource
		if userID == viewer {
			src = "own"
		}
		item := FeedPageItem{
			"kind":                        "feed_post",
			"id":                          id,
			"user_id":                     userID,
			"author":                      author,
			"body":                        body,
			"image_url":                   img,
			"referenced_movie_card_id":    refMovie,
			"source_comment_id":           sourceComment,
			"created_at":                  created,
			"feed_source":                 src,
			"referenced_card":             nil,
			"reactions":                   emptyReactions(),
			"comments_count":              commentCounts[id],
			"comments_preview":            []any{},
			"body_referenced_movie_cards": []any{},
			"body_referenced_mentions":    []any{},
			"source_comment":              nil,
			"achievement_slug":            nil,
			"achievement_title":           nil,
			"achievement_rarity_percent":  nil,
		}
		byID[id] = item
	}
	sums, err := reactions.Load(ctx, pool, viewer, "feed_post", ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if it, ok := byID[id]; ok {
			if s, ok := sums[id]; ok {
				it["reactions"] = s
			}
			order = append(order, it)
		}
	}
	pageMaps := make([]map[string]any, len(order))
	for i := range order {
		pageMaps[i] = order[i]
	}
	if err := feedposts.EnrichFeedPageItems(ctx, pool, viewer, pageMaps); err != nil {
		return nil, err
	}
	return order, nil
}

type personalCursor struct {
	SortAt time.Time
	Rank   int
	ID     int
}

func encodePersonalCursor(sortAt time.Time, rank, id int) string {
	payload, _ := json.Marshal(map[string]any{
		"v": 1, "t": sortAt.UTC().Format(time.RFC3339), "kr": rank, "id": id,
	})
	b64 := base64.RawURLEncoding.EncodeToString(payload)
	return cursorPrefixPersonal + b64
}

func decodePersonalCursor(cursor *string) *personalCursor {
	if cursor == nil || *cursor == "" {
		return nil
	}
	s := *cursor
	if len(s) < len(cursorPrefixPersonal) || s[:len(cursorPrefixPersonal)] != cursorPrefixPersonal {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s[len(cursorPrefixPersonal):])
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
	return &personalCursor{SortAt: t.UTC(), Rank: int(krF), ID: int(idF)}
}
