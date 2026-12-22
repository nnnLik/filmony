package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

var ErrCommentNotFound = errors.New("comment not found")

// ListComments loads flat root comments or replies for a parent.
func ListComments(
	ctx context.Context,
	pool *pgxpool.Pool,
	queries *db.Queries,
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
	cardID32, err := safeint.Int32FromInt(cardID)
	if err != nil {
		return CommentPage{}, err
	}
	_, err = queries.UserCardExistsByID(ctx, cardID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentPage{}, ErrNotFound
	}
	if err != nil {
		return CommentPage{}, err
	}
	if parentID != nil {
		parentID32, err := safeint.Int32FromInt(*parentID)
		if err != nil {
			return CommentPage{}, err
		}
		parentCard, err := queries.GetCardCommentCardIDByCommentID(ctx, parentID32)
		if errors.Is(err, pgx.ErrNoRows) {
			return CommentPage{}, ErrCommentNotFound
		}
		if err != nil {
			return CommentPage{}, err
		}
		if int(parentCard) != cardID {
			return CommentPage{}, ErrCommentNotFound
		}
	}

	fetchLimit, err := safeint.Int32FromInt(limit + 1)
	if err != nil {
		return CommentPage{}, err
	}
	rows, err := listCommentRows(ctx, queries, cardID, parentID, cursor, fetchLimit, flat)
	if err != nil {
		return CommentPage{}, err
	}

	items := make([]Comment, 0, len(rows))
	for _, r := range rows {
		c := commentFromListRow(r.ID, r.CardID, r.ParentCommentID, r.Text, r.ImageUrl, r.CreatedAt,
			pgconv.FromUUID(r.ID_2), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName)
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
	return CommentPage{Items: items, NextCursor: next}, nil
}

type commentListRow struct {
	ID              int32
	CardID          int32
	ParentCommentID pgtype.Int4
	Text            string
	ImageUrl        pgtype.Text
	CreatedAt       pgtype.Timestamp
	ID_2            pgtype.UUID
	ProfileSlug     string
	Username        pgtype.Text
	FirstName       pgtype.Text
	LastName        pgtype.Text
	PhotoUrl        pgtype.Text
	DisplayName     pgtype.Text
}

func listCommentRows(ctx context.Context, queries *db.Queries, cardID int, parentID, cursor *int, limit int32, flat bool) ([]commentListRow, error) {
	cid, err := safeint.Int32FromInt(cardID)
	if err != nil {
		return nil, err
	}
	var parentInt4 pgtype.Int4
	if parentID != nil {
		p32, err := safeint.Int32FromInt(*parentID)
		if err != nil {
			return nil, err
		}
		parentInt4 = pgtype.Int4{Int32: p32, Valid: true}
	}
	switch {
	case flat && cursor != nil:
		cur, err := safeint.Int32FromInt(*cursor)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListCardCommentsFlatAfterID(ctx, db.ListCardCommentsFlatAfterIDParams{
			CardID: cid, ID: cur, Limit: limit,
		})
		return mapFlatAfterCommentRows(rows), err
	case flat:
		rows, err := queries.ListCardCommentsFlat(ctx, db.ListCardCommentsFlatParams{CardID: cid, Limit: limit})
		return mapFlatCommentRows(rows), err
	case parentID != nil && cursor != nil:
		cur, err := safeint.Int32FromInt(*cursor)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListCardCommentsRepliesAfterID(ctx, db.ListCardCommentsRepliesAfterIDParams{
			CardID: cid, ParentCommentID: parentInt4, ID: cur, Limit: limit,
		})
		return mapReplyAfterCommentRows(rows), err
	case parentID != nil:
		rows, err := queries.ListCardCommentsReplies(ctx, db.ListCardCommentsRepliesParams{
			CardID: cid, ParentCommentID: parentInt4, Limit: limit,
		})
		return mapReplyCommentRows(rows), err
	case cursor != nil:
		cur, err := safeint.Int32FromInt(*cursor)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListCardCommentsRootsAfterID(ctx, db.ListCardCommentsRootsAfterIDParams{
			CardID: cid, ID: cur, Limit: limit,
		})
		return mapRootAfterCommentRows(rows), err
	default:
		rows, err := queries.ListCardCommentsRoots(ctx, db.ListCardCommentsRootsParams{CardID: cid, Limit: limit})
		return mapRootCommentRows(rows), err
	}
}

func mapRootCommentRows(rows []db.ListCardCommentsRootsRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapRootAfterCommentRows(rows []db.ListCardCommentsRootsAfterIDRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapReplyCommentRows(rows []db.ListCardCommentsRepliesRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapReplyAfterCommentRows(rows []db.ListCardCommentsRepliesAfterIDRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapFlatCommentRows(rows []db.ListCardCommentsFlatRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapFlatAfterCommentRows(rows []db.ListCardCommentsFlatAfterIDRow) []commentListRow {
	out := make([]commentListRow, len(rows))
	for i, r := range rows {
		out[i] = commentListRow{
			ID: r.ID, CardID: r.CardID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			ImageUrl: r.ImageUrl, CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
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
func GetCommentByID(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, viewerID uuid.UUID, commentID int) (Comment, error) {
	commentID32, err := safeint.Int32FromInt(commentID)
	if err != nil {
		return Comment{}, err
	}
	row, err := queries.GetCardCommentByID(ctx, commentID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrCommentNotFound
	}
	if err != nil {
		return Comment{}, err
	}
	c := commentFromListRow(row.ID, row.CardID, row.ParentCommentID, row.Text, row.ImageUrl, row.CreatedAt,
		pgconv.FromUUID(row.ID_2), row.ProfileSlug, row.Username, row.FirstName, row.LastName, row.PhotoUrl, row.DisplayName)
	c.ReferencedMovieCards = []any{}
	c.ReferencedMentions = []any{}
	if sums, err := reactions.Load(ctx, pool, viewerID, "movie_card_comment", []int{commentID}); err != nil {
		return Comment{}, err
	} else if s, ok := sums[commentID]; ok {
		c.Reactions = reactionSummaryFrom(s)
	} else {
		c.Reactions = emptyReactions()
	}
	replies, err := queries.CountCardCommentReplies(ctx, pgtype.Int4{Int32: commentID32, Valid: true})
	if err != nil {
		return Comment{}, err
	}
	c.RepliesCount = int(replies)
	c.TotalDescendantsCount = int(replies)
	return c, nil
}
