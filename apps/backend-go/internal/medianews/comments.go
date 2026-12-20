package medianews

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

// ErrCommentNotFound when parent comment is missing or mismatched.
var ErrCommentNotFound = errors.New("comment not found")

// CommentAuthor mirrors feed comment author fields.
type CommentAuthor struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
	DisplayName *string   `json:"display_name"`
}

// CommentItem mirrors media news comment API shape.
type CommentItem struct {
	ID                    int                     `json:"id"`
	MediaNewsID           int                     `json:"media_news_id"`
	ParentCommentID       *int                    `json:"parent_comment_id"`
	Text                  string                  `json:"text"`
	CreatedAt             time.Time               `json:"created_at"`
	RepliesCount          int                     `json:"replies_count"`
	TotalDescendantsCount int                     `json:"total_descendants_count"`
	Author                CommentAuthor           `json:"author"`
	Reactions             profile.ReactionSummary `json:"reactions"`
	ReferencedMovieCards  []any                   `json:"referenced_movie_cards"`
	ReferencedMentions    []any                   `json:"referenced_mentions"`
}

// CommentListResponse paginated comments.
type CommentListResponse struct {
	Items      []CommentItem `json:"items"`
	NextCursor *int          `json:"next_cursor"`
}

// ListComments lists root comments or replies for a media news cluster.
func ListComments(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	clusterID int,
	parentID *int,
	cursor *int,
	limit int,
	flat bool,
) (CommentListResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	var exists int
	err := pool.QueryRow(ctx, `SELECT id FROM media_news_cluster WHERE id = $1`, clusterID).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentListResponse{}, ErrNotFound
	}
	if err != nil {
		return CommentListResponse{}, err
	}
	if parentID != nil {
		var pid int
		err := pool.QueryRow(ctx, `SELECT media_news_id FROM media_news_comment WHERE id = $1`, *parentID).Scan(&pid)
		if errors.Is(err, pgx.ErrNoRows) || pid != clusterID {
			return CommentListResponse{}, ErrCommentNotFound
		}
		if err != nil {
			return CommentListResponse{}, err
		}
	}
	args := []any{clusterID}
	where := `WHERE c.media_news_id = $1`
	argn := 2
	if !flat && parentID == nil {
		where += ` AND c.parent_comment_id IS NULL`
	} else if parentID != nil {
		where += ` AND c.parent_comment_id = $2`
		args = append(args, *parentID)
		argn++
	}
	if cursor != nil {
		where += ` AND c.id > $` + itoa(argn)
		args = append(args, *cursor)
		argn++
	}
	args = append(args, limit+1)
	q := `
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
` + where + ` ORDER BY c.id ASC LIMIT $` + itoa(argn)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return CommentListResponse{}, err
	}
	defer rows.Close()

	var items []CommentItem
	var ids []int
	for rows.Next() {
		var it CommentItem
		var authorID uuid.UUID
		if err := rows.Scan(
			&it.ID, &it.MediaNewsID, &it.ParentCommentID, &it.Text, &it.CreatedAt,
			&authorID, &it.Author.ProfileSlug, &it.Author.Username, &it.Author.FirstName,
			&it.Author.LastName, &it.Author.PhotoURL, &it.Author.DisplayName,
		); err != nil {
			return CommentListResponse{}, err
		}
		it.Author.ID = authorID
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
		it.ReferencedMovieCards = []any{}
		it.ReferencedMentions = []any{}
		items = append(items, it)
		ids = append(ids, it.ID)
	}
	if err := rows.Err(); err != nil {
		return CommentListResponse{}, err
	}
	repliesCount := map[int]int{}
	if len(ids) > 0 {
		rrows, err := pool.Query(ctx, `
SELECT parent_comment_id, COUNT(*) FROM media_news_comment
WHERE parent_comment_id = ANY($1) GROUP BY parent_comment_id`, ids)
		if err != nil {
			return CommentListResponse{}, err
		}
		for rrows.Next() {
			var pid, cnt int
			if err := rrows.Scan(&pid, &cnt); err != nil {
				rrows.Close()
				return CommentListResponse{}, err
			}
			repliesCount[pid] = cnt
		}
		rrows.Close()
	}
	for i := range items {
		items[i].RepliesCount = repliesCount[items[i].ID]
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if items == nil {
		items = []CommentItem{}
	}
	if err := attachMediaNewsCommentReactions(ctx, pool, viewerID, items); err != nil {
		return CommentListResponse{}, err
	}
	var next *int
	if hasMore {
		last := items[len(items)-1].ID
		next = &last
	}
	return CommentListResponse{Items: items, NextCursor: next}, nil
}

func attachMediaNewsCommentReactions(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []CommentItem) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	sums, err := reactions.Load(ctx, pool, viewerID, "media_news_comment", ids)
	if err != nil {
		return err
	}
	for i := range items {
		if s, ok := sums[items[i].ID]; ok {
			items[i].Reactions = reactionSummaryFromLoad(s)
		}
	}
	return nil
}

// GetCommentByID loads one comment with the same JSON shape as list items.
func GetCommentByID(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, commentID int) (CommentItem, error) {
	const q = `
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.id = $1`
	var (
		it       CommentItem
		authorID uuid.UUID
	)
	err := pool.QueryRow(ctx, q, commentID).Scan(
		&it.ID, &it.MediaNewsID, &it.ParentCommentID, &it.Text, &it.CreatedAt,
		&authorID, &it.Author.ProfileSlug, &it.Author.Username, &it.Author.FirstName,
		&it.Author.LastName, &it.Author.PhotoURL, &it.Author.DisplayName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentItem{}, ErrCommentNotFound
	}
	if err != nil {
		return CommentItem{}, err
	}
	it.Author.ID = authorID
	it.ReferencedMovieCards = []any{}
	it.ReferencedMentions = []any{}
	if sums, err := reactions.Load(ctx, pool, viewerID, "media_news_comment", []int{commentID}); err != nil {
		return CommentItem{}, err
	} else if s, ok := sums[commentID]; ok {
		it.Reactions = reactionSummaryFromLoad(s)
	} else {
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
	}
	var replies int
	err = pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM media_news_comment WHERE parent_comment_id = $1`, commentID).Scan(&replies)
	if err != nil {
		return CommentItem{}, err
	}
	it.RepliesCount = replies
	it.TotalDescendantsCount = replies
	return it, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
