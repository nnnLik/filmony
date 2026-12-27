package medianews

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

func enrichFeedItems(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, items []map[string]any) error {
	if len(items) == 0 {
		return nil
	}
	var clusterIDs []int
	idxByCluster := map[int]int{}
	for i, it := range items {
		kind, _ := it["kind"].(string)
		if kind != "media_news" {
			continue
		}
		id := intFromAny(it["id"])
		if id == 0 {
			continue
		}
		clusterIDs = append(clusterIDs, id)
		idxByCluster[id] = i
	}
	if len(clusterIDs) == 0 {
		return nil
	}
	counts, err := mediaNewsCommentCounts(ctx, pool, clusterIDs)
	if err != nil {
		return err
	}
	postRx, err := reactions.Load(ctx, pool, viewer, "media_news", clusterIDs)
	if err != nil {
		return err
	}
	previews, err := loadCommentsPreview(ctx, pool, viewer, clusterIDs)
	if err != nil {
		return err
	}
	for _, cid := range clusterIDs {
		idx := idxByCluster[cid]
		it := items[idx]
		it["comments_count"] = counts[cid]
		if s, ok := postRx[cid]; ok {
			it["reactions"] = s
		} else {
			it["reactions"] = reactions.Summary{Counts: []reactions.Count{}, MyReactionTypeIDs: []int{}}
		}
		it["comments_preview"] = emptyPreview(previews.byCluster[cid])
		if slug, ok := it["source_slug"].(string); ok {
			title, _ := it["title"].(string)
			it["feed_reason_lines"] = FeedReasonLines(slug, title)
		}
	}
	return nil
}

func mediaNewsCommentCounts(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]int, error) {
	out := map[int]int{}
	if len(ids) == 0 {
		return out, nil
	}
	id32 := make([]int32, len(ids))
	for i, id := range ids {
		id32[i] = int32(id)
	}
	rows, err := db.New(pool).CountMediaNewsCommentsByClusterIDs(ctx, id32)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[int(row.MediaNewsID)] = int(row.Column2)
	}
	return out, nil
}

type commentsPreviewBundle struct {
	byCluster map[int][]any
}

func loadCommentsPreview(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, clusterIDs []int) (commentsPreviewBundle, error) {
	out := commentsPreviewBundle{
		byCluster: make(map[int][]any, len(clusterIDs)),
	}
	if len(clusterIDs) == 0 {
		return out, nil
	}
	id32 := make([]int32, len(clusterIDs))
	for i, id := range clusterIDs {
		id32[i] = int32(id)
	}
	rows, err := db.New(pool).ListMediaNewsCommentsPreview(ctx, id32)
	if err != nil {
		return out, err
	}

	var commentIDs []int32
	var loaded []CommentItem
	for _, row := range rows {
		var it CommentItem
		authorID := pgconv.FromUUID(row.UserID)
		var parent *int
		if row.ParentCommentID.Valid {
			p := int(row.ParentCommentID.Int32)
			parent = &p
		}
		created := row.CreatedAt.Time
		if !row.CreatedAt.Valid {
			created = time.Time{}
		}
		it = CommentItem{
			ID: int(row.ID), MediaNewsID: int(row.MediaNewsID), ParentCommentID: parent, Text: row.Text, CreatedAt: created,
			Author: CommentAuthor{
				ID: authorID, ProfileSlug: row.ProfileSlug, Username: pgconv.TextPtr(row.Username),
				FirstName: pgconv.TextPtr(row.FirstName), LastName: pgconv.TextPtr(row.LastName),
				PhotoURL: pgconv.TextPtr(row.PhotoUrl), DisplayName: pgconv.TextPtr(row.DisplayName),
			},
		}
		it.Author.ID = authorID
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
		it.ReferencedMovieCards = []any{}
		it.ReferencedMentions = []any{}
		loaded = append(loaded, it)
		commentIDs = append(commentIDs, int32(it.ID))
	}

	repliesCount := map[int]int{}
	if len(commentIDs) > 0 {
		rrows, err := db.New(pool).CountMediaNewsCommentRepliesByParentIDs(ctx, commentIDs)
		if err != nil {
			return out, err
		}
		for _, rc := range rrows {
			if rc.ParentCommentID.Valid {
				repliesCount[int(rc.ParentCommentID.Int32)] = int(rc.Count)
			}
		}
	}

	rxIDs := make([]int, len(commentIDs))
	for i, id := range commentIDs {
		rxIDs[i] = int(id)
	}
	commentRx, err := reactions.Load(ctx, pool, viewerID, "media_news_comment", rxIDs)
	if err != nil {
		return out, err
	}

	for _, it := range loaded {
		it.RepliesCount = repliesCount[it.ID]
		it.TotalDescendantsCount = repliesCount[it.ID]
		if s, ok := commentRx[it.ID]; ok {
			it.Reactions = reactionSummaryFromLoad(s)
		}
		out.byCluster[it.MediaNewsID] = append(out.byCluster[it.MediaNewsID], it)
	}
	return out, nil
}

func reactionSummaryFromLoad(s reactions.Summary) profile.ReactionSummary {
	counts := make([]any, len(s.Counts))
	for i := range s.Counts {
		counts[i] = s.Counts[i]
	}
	return profile.ReactionSummary{Counts: counts, MyReactionTypeIDs: s.MyReactionTypeIDs}
}

func emptyPreview(v []any) []any {
	if v == nil {
		return []any{}
	}
	return v
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
