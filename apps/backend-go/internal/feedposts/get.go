package feedposts

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/profile"
)

// ErrNotFound when feed post is missing.
var ErrNotFound = errors.New("feed post not found")

// GetFeedItem loads a single post with the same JSON shape as profile feed posts.
func GetFeedItem(ctx context.Context, pool *pgxpool.Pool, postID int, viewerID uuid.UUID) (profile.FeedPostItem, error) {
	postID32, err := safeint.Int32FromInt(postID)
	if err != nil {
		return profile.FeedPostItem{}, err
	}
	row, err := db.New(pool).GetFeedPostItemByID(ctx, postID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return profile.FeedPostItem{}, ErrNotFound
	}
	if err != nil {
		return profile.FeedPostItem{}, err
	}
	var item profile.FeedPostItem
	item.ID = int(row.ID)
	item.UserID = pgconv.FromUUID(row.UserID)
	item.Body = row.Body
	item.ImageURL = pgconv.TextPtr(row.ImageUrl)
	item.ReferencedMovieCardID = pgconv.Int4Ptr(row.ReferencedCardID)
	item.SourceCommentID = pgconv.Int4Ptr(row.SourceCommentID)
	if row.CreatedAt.Valid {
		item.CreatedAt = row.CreatedAt.Time
	}
	item.Kind = "feed_post"
	item.FeedSource = "feed_posts"
	item.Author = profile.CommentAuthor{
		ID:          item.UserID,
		ProfileSlug: row.ProfileSlug,
		Username:    pgconv.TextPtr(row.Username),
		FirstName:   pgconv.TextPtr(row.FirstName),
		LastName:    pgconv.TextPtr(row.LastName),
		PhotoURL:    pgconv.TextPtr(row.PhotoUrl),
		DisplayName: pgconv.TextPtr(row.DisplayName),
	}
	item.AchievementSlug = pgconv.TextPtr(row.Slug)
	item.AchievementTitle = pgconv.TextPtr(row.Title)
	item.AchievementRarityPercent = pgconv.NumericPtr(row.RarityPercent)
	items := []profile.FeedPostItem{item}
	if err := EnrichProfileItems(ctx, pool, viewerID, items); err != nil {
		return profile.FeedPostItem{}, err
	}
	return items[0], nil
}
