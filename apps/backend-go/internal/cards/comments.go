package cards

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/reactions"
)

var ErrCommentNotFound = errors.New("comment not found")

// ListComments loads flat root comments or replies for a parent.
func ListComments(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	cardID int,
	parentID *int,
	cursor *int,
	limit int,
	flat bool,
) (CommentPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	var exists int
	err := pool.QueryRow(ctx, `SELECT 1 FROM user_card WHERE id = $1`, cardID).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentPage{}, ErrNotFound
	}
	if err != nil {
		return CommentPage{}, err
	}
	if parentID != nil {
		var parentCard int
		err := pool.QueryRow(ctx, `SELECT card_id FROM card_comment WHERE id = $1`, *parentID).Scan(&parentCard)
		if errors.Is(err, pgx.ErrNoRows) {
			return CommentPage{}, ErrCommentNotFound
		}
		if err != nil {
			return CommentPage{}, err
		}
		if parentCard != cardID {
			return CommentPage{}, ErrCommentNotFound
		}
	}

	q := `
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1`
	args := []any{cardID}
	argn := 2
	if !flat && parentID == nil {
		q += ` AND cc.parent_comment_id IS NULL`
	}
	if parentID != nil {
		q += fmt.Sprintf(` AND cc.parent_comment_id = $%d`, argn)
		args = append(args, *parentID)
		argn++
	}
	if cursor != nil {
		q += fmt.Sprintf(` AND cc.id > $%d`, argn)
		args = append(args, *cursor)
	}
	q += ` ORDER BY cc.id ASC LIMIT ` + strconv.Itoa(limit+1)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return CommentPage{}, err
	}
	defer rows.Close()

	items := make([]Comment, 0)
	for rows.Next() {
		var c Comment
		var author CommentAuthor
		if err := rows.Scan(
			&c.ID, &c.MovieCardID, &c.ParentCommentID, &c.Text, &c.ImageURL, &c.CreatedAt,
			&author.ID, &author.ProfileSlug, &author.Username, &author.FirstName, &author.LastName,
			&author.PhotoURL, &author.DisplayName,
		); err != nil {
			return CommentPage{}, err
		}
		c.Author = author
		c.Reactions = emptyReactions()
		c.ReferencedMovieCards = []any{}
		c.ReferencedMentions = []any{}
		items = append(items, c)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var next *int
	if hasMore && len(items) > 0 {
		id := items[len(items)-1].ID
		next = &id
	}
	if items == nil {
		items = []Comment{}
	}
	if err := attachCommentReactions(ctx, pool, viewerID, items); err != nil {
		return CommentPage{}, err
	}
	return CommentPage{Items: items, NextCursor: next}, rows.Err()
}

func attachCommentReactions(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []Comment) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	sums, err := reactions.Load(ctx, pool, viewerID, "movie_card_comment", ids)
	if err != nil {
		return err
	}
	for i := range items {
		if s, ok := sums[items[i].ID]; ok {
			items[i].Reactions = reactionSummaryFrom(s)
		}
	}
	return nil
}

// GetCommentByID loads one comment with the same JSON shape as list items.
func GetCommentByID(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, commentID int) (Comment, error) {
	const q = `
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.id = $1`
	var (
		c      Comment
		author CommentAuthor
	)
	err := pool.QueryRow(ctx, q, commentID).Scan(
		&c.ID, &c.MovieCardID, &c.ParentCommentID, &c.Text, &c.ImageURL, &c.CreatedAt,
		&author.ID, &author.ProfileSlug, &author.Username, &author.FirstName, &author.LastName,
		&author.PhotoURL, &author.DisplayName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrCommentNotFound
	}
	if err != nil {
		return Comment{}, err
	}
	c.Author = author
	c.ReferencedMovieCards = []any{}
	c.ReferencedMentions = []any{}
	if sums, err := reactions.Load(ctx, pool, viewerID, "movie_card_comment", []int{commentID}); err != nil {
		return Comment{}, err
	} else if s, ok := sums[commentID]; ok {
		c.Reactions = reactionSummaryFrom(s)
	} else {
		c.Reactions = emptyReactions()
	}
	var replies int
	err = pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM card_comment WHERE parent_comment_id = $1`, commentID).Scan(&replies)
	if err != nil {
		return Comment{}, err
	}
	c.RepliesCount = replies
	c.TotalDescendantsCount = replies
	return c, nil
}
