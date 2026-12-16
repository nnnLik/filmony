package feedposts

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/profile"
)

// ErrNotFound when feed post is missing.
var ErrNotFound = errors.New("feed post not found")

// GetFeedItem loads a single post with the same JSON shape as profile feed posts.
func GetFeedItem(ctx context.Context, pool *pgxpool.Pool, postID int, viewerID uuid.UUID) (profile.FeedPostItem, error) {
	const q = `
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       fp.achievement_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       a.slug, a.title, a.rarity_percent
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
LEFT JOIN achievement a ON a.id = fp.achievement_id
WHERE fp.id = $1`
	var (
		item                                                         profile.FeedPostItem
		refCard, srcComment, achID                                   *int
		slug                                                         string
		username, first, last, photo, display                        *string
		achSlug, achTitle                                            *string
		achRarity                                                    *float64
	)
	err := pool.QueryRow(ctx, q, postID).Scan(
		&item.ID, &item.UserID, &item.Body, &item.ImageURL, &refCard, &srcComment, &item.CreatedAt,
		&achID, &slug, &username, &first, &last, &photo, &display, &achSlug, &achTitle, &achRarity,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return profile.FeedPostItem{}, ErrNotFound
	}
	if err != nil {
		return profile.FeedPostItem{}, err
	}
	item.Kind = "feed_post"
	item.ReferencedMovieCardID = refCard
	item.SourceCommentID = srcComment
	item.FeedSource = "feed_posts"
	item.Author = profile.CommentAuthor{
		ID: item.UserID, ProfileSlug: slug, Username: username, FirstName: first,
		LastName: last, PhotoURL: photo, DisplayName: display,
	}
	item.AchievementSlug = achSlug
	item.AchievementTitle = achTitle
	item.AchievementRarityPercent = achRarity
	items := []profile.FeedPostItem{item}
	if err := EnrichProfileItems(ctx, pool, viewerID, items); err != nil {
		return profile.FeedPostItem{}, err
	}
	return items[0], nil
}