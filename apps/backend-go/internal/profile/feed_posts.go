package profile

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ListFeedPosts returns profile text posts tab content.
func ListFeedPosts(ctx context.Context, pool *pgxpool.Pool, userID, viewerID uuid.UUID, cursor string, limit int) (FeedPostsPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	q := db.New(pool)
	uid := pgconv.UUID(userID)
	fetchLimit := int32(limit + 1)

	var sqlRows []db.ListProfileFeedPostsByUserRow
	var err error
	if strings.TrimSpace(cursor) != "" {
		ts, id, ok := decodeFeedPostCursor(cursor)
		if !ok {
			return FeedPostsPage{}, ErrInvalidCursor
		}
		before, err := q.ListProfileFeedPostsByUserBeforeCursor(ctx, db.ListProfileFeedPostsByUserBeforeCursorParams{
			UserID:    uid,
			CreatedAt: pgtype.Timestamp{Time: ts, Valid: true},
			ID:        int32(id),
			Limit:     fetchLimit,
		})
		if err != nil {
			return FeedPostsPage{}, err
		}
		sqlRows = mapProfileFeedPostsBeforeCursor(before)
	} else {
		sqlRows, err = q.ListProfileFeedPostsByUser(ctx, db.ListProfileFeedPostsByUserParams{
			UserID: uid,
			Limit:  fetchLimit,
		})
		if err != nil {
			return FeedPostsPage{}, err
		}
	}

	items := make([]FeedPostItem, 0, len(sqlRows))
	for _, row := range sqlRows {
		items = append(items, feedPostItemFromSQLRow(row))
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

func mapProfileFeedPostsBeforeCursor(rows []db.ListProfileFeedPostsByUserBeforeCursorRow) []db.ListProfileFeedPostsByUserRow {
	out := make([]db.ListProfileFeedPostsByUserRow, len(rows))
	for i, r := range rows {
		out[i] = db.ListProfileFeedPostsByUserRow(r)
	}
	return out
}

func feedPostItemFromSQLRow(row db.ListProfileFeedPostsByUserRow) FeedPostItem {
	uid := pgconv.FromUUID(row.UserID)
	created := row.CreatedAt.Time
	if !row.CreatedAt.Valid {
		created = time.Time{}
	}
	return FeedPostItem{
		Kind: "feed_post", ID: int(row.ID), UserID: uid, Body: row.Body, ImageURL: pgconv.TextPtr(row.ImageUrl),
		ReferencedMovieCardID: pgconv.Int4Ptr(row.ReferencedCardID), SourceCommentID: pgconv.Int4Ptr(row.SourceCommentID),
		CreatedAt: created, FeedSource: "feed_posts", ReferencedCard: nil,
		Reactions:     ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}},
		CommentsCount: 0, CommentsPreview: []any{}, BodyReferencedMovieCards: []any{}, BodyReferencedMentions: []any{},
		SourceComment: nil,
		Author: CommentAuthor{
			ID: uid, ProfileSlug: row.ProfileSlug, Username: pgconv.TextPtr(row.Username),
			FirstName: pgconv.TextPtr(row.FirstName), LastName: pgconv.TextPtr(row.LastName),
			PhotoURL: pgconv.TextPtr(row.PhotoUrl), DisplayName: pgconv.TextPtr(row.DisplayName),
		},
	}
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
