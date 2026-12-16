package profile

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListFeedPosts returns profile text posts tab content.
func ListFeedPosts(ctx context.Context, pool *pgxpool.Pool, userID, viewerID uuid.UUID, cursor string, limit int) (FeedPostsPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	args := []any{userID}
	where := `WHERE fp.user_id = $1`
	argn := 2
	if strings.TrimSpace(cursor) != "" {
		ts, id, ok := decodeFeedPostCursor(cursor)
		if !ok {
			return FeedPostsPage{}, ErrInvalidCursor
		}
		where += fmt.Sprintf(` AND (fp.created_at < $%d OR (fp.created_at = $%d AND fp.id < $%d))`, argn, argn, argn+1)
		args = append(args, ts, id)
		argn += 2
	}
	args = append(args, limit+1)
	q := fmt.Sprintf(`
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       fp.achievement_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
%s
ORDER BY fp.created_at DESC, fp.id DESC
LIMIT $%d`, where, argn)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return FeedPostsPage{}, err
	}
	defer rows.Close()

	var items []FeedPostItem
	for rows.Next() {
		var (
			id                                                          int
			uid                                                         uuid.UUID
			body                                                        string
			imageURL                                                    *string
			refCard, srcComment, achID                                  *int
			created                                                     time.Time
			slug                                                        string
			username, first, last, photo, display                       *string
		)
		if err := rows.Scan(&id, &uid, &body, &imageURL, &refCard, &srcComment, &created, &achID, &slug, &username, &first, &last, &photo, &display); err != nil {
			return FeedPostsPage{}, err
		}
		item := FeedPostItem{
			Kind: "feed_post", ID: id, UserID: uid, Body: body, ImageURL: imageURL,
			ReferencedMovieCardID: refCard, SourceCommentID: srcComment, CreatedAt: created,
			FeedSource: "feed_posts", ReferencedCard: nil, Reactions: ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}},
			CommentsCount: 0, CommentsPreview: []any{}, BodyReferencedMovieCards: []any{}, BodyReferencedMentions: []any{},
			SourceComment: nil,
			Author: CommentAuthor{ID: uid, ProfileSlug: slug, Username: username, FirstName: first, LastName: last, PhotoURL: photo, DisplayName: display},
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return FeedPostsPage{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if items == nil {
		items = []FeedPostItem{}
	}
	if err := enrichFeedPostItems(ctx, pool, viewerID, items); err != nil {
		return FeedPostsPage{}, err
	}
	var next *string
	if hasMore {
		last := items[len(items)-1]
		cur := encodeFeedPostCursor(last.CreatedAt, last.ID)
		next = &cur
	}
	return FeedPostsPage{Items: items, NextCursor: next}, nil
}

func encodeFeedPostCursor(t time.Time, id int) string {
	return fmt.Sprintf("ufp1.%d.%d", t.UTC().UnixMicro(), id)
}

func decodeFeedPostCursor(cur string) (time.Time, int, bool) {
	parts := strings.Split(cur, ".")
	if len(parts) != 3 || parts[0] != "ufp1" {
		return time.Time{}, 0, false
	}
	var us int64
	var id int
	if _, err := fmt.Sscanf(parts[1]+" "+parts[2], "%d %d", &us, &id); err != nil {
		return time.Time{}, 0, false
	}
	return time.UnixMicro(us).UTC(), id, true
}