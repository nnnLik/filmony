package medianews

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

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
	}
	return nil
}

func mediaNewsCommentCounts(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]int, error) {
	out := map[int]int{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := pool.Query(ctx, `
SELECT media_news_id, COUNT(*)::int FROM media_news_comment WHERE media_news_id = ANY($1) GROUP BY media_news_id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid, n int
		if err := rows.Scan(&pid, &n); err != nil {
			return nil, err
		}
		out[pid] = n
	}
	return out, rows.Err()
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
	rows, err := pool.Query(ctx, `
SELECT id, media_news_id, parent_comment_id, text, created_at,
       user_id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM (
  SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
         u.id AS user_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
         ROW_NUMBER() OVER (PARTITION BY c.media_news_id ORDER BY c.id DESC) AS rn
  FROM media_news_comment c
  JOIN "user" u ON u.id = c.user_id
  WHERE c.media_news_id = ANY($1) AND c.parent_comment_id IS NULL
) t
WHERE rn <= 3
ORDER BY media_news_id, id DESC`, clusterIDs)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	var commentIDs []int
	var loaded []CommentItem
	for rows.Next() {
		var it CommentItem
		var authorID uuid.UUID
		if err := rows.Scan(
			&it.ID, &it.MediaNewsID, &it.ParentCommentID, &it.Text, &it.CreatedAt,
			&authorID, &it.Author.ProfileSlug, &it.Author.Username, &it.Author.FirstName,
			&it.Author.LastName, &it.Author.PhotoURL, &it.Author.DisplayName,
		); err != nil {
			return out, err
		}
		it.Author.ID = authorID
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
		it.ReferencedMovieCards = []any{}
		it.ReferencedMentions = []any{}
		loaded = append(loaded, it)
		commentIDs = append(commentIDs, it.ID)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	repliesCount := map[int]int{}
	if len(commentIDs) > 0 {
		rrows, err := pool.Query(ctx, `
SELECT parent_comment_id, COUNT(*)::int FROM media_news_comment
WHERE parent_comment_id = ANY($1) GROUP BY parent_comment_id`, commentIDs)
		if err != nil {
			return out, err
		}
		for rrows.Next() {
			var pid, cnt int
			if err := rrows.Scan(&pid, &cnt); err != nil {
				rrows.Close()
				return out, err
			}
			repliesCount[pid] = cnt
		}
		rrows.Close()
	}

	commentRx, err := reactions.Load(ctx, pool, viewerID, "media_news_comment", commentIDs)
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
