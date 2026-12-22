package medianews

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

// ErrCommentNotFound when parent comment is missing or mismatched.
var ErrCommentNotFound = errors.New("comment not found")

// CommentAuthor mirrors UserCardCommentAuthorResponse fields.
type CommentAuthor struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
	DisplayName *string   `json:"display_name"`
}

// CommentItem mirrors MediaNewsCommentResponse.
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

// CommentListResponse mirrors MediaNewsCommentListResponse.
type CommentListResponse struct {
	Items      []CommentItem `json:"items"`
	NextCursor *int          `json:"next_cursor"`
}

// ListComments lists root comments or replies for a media news cluster.
func ListComments(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	postID int,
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
	q := db.New(pool)
	postID32, err := safeint.Int32FromInt(postID)
	if err != nil {
		return CommentListResponse{}, err
	}
	_, err = q.GetMediaNewsClusterID(ctx, postID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentListResponse{}, ErrNotFound
	}
	if err != nil {
		return CommentListResponse{}, err
	}
	if parentID != nil {
		parentID32, err := safeint.Int32FromInt(*parentID)
		if err != nil {
			return CommentListResponse{}, err
		}
		parentPost, err := q.GetMediaNewsCommentClusterID(ctx, parentID32)
		if errors.Is(err, pgx.ErrNoRows) || parentPost != postID32 {
			return CommentListResponse{}, ErrCommentNotFound
		}
		if err != nil {
			return CommentListResponse{}, err
		}
	}

	fetchLimit, err := safeint.Int32FromInt(limit + 1)
	if err != nil {
		return CommentListResponse{}, err
	}
	rows, err := listMediaNewsCommentRows(ctx, q, postID, parentID, cursor, fetchLimit, flat)
	if err != nil {
		return CommentListResponse{}, err
	}

	items := make([]CommentItem, 0, len(rows))
	var ids []int32
	for _, r := range rows {
		items = append(items, commentItemFromListRow(r))
		ids = append(ids, r.ID)
	}

	repliesCount := map[int]int{}
	if len(ids) > 0 {
		rcRows, err := q.CountMediaNewsCommentRepliesByParentIDs(ctx, ids)
		if err != nil {
			return CommentListResponse{}, err
		}
		for _, rc := range rcRows {
			if rc.ParentCommentID.Valid {
				repliesCount[int(rc.ParentCommentID.Int32)] = int(rc.Count)
			}
		}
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
	if hasMore && len(items) > 0 {
		last := items[len(items)-1].ID
		next = &last
	}
	return CommentListResponse{Items: items, NextCursor: next}, nil
}

type mediaNewsCommentListRow struct {
	ID              int32
	MediaNewsID     int32
	ParentCommentID pgtype.Int4
	Text            string
	CreatedAt       pgtype.Timestamp
	ID_2            pgtype.UUID
	ProfileSlug     string
	Username        pgtype.Text
	FirstName       pgtype.Text
	LastName        pgtype.Text
	PhotoUrl        pgtype.Text
	DisplayName     pgtype.Text
}

func listMediaNewsCommentRows(ctx context.Context, queries *db.Queries, postID int, parentID, cursor *int, limit int32, flat bool) ([]mediaNewsCommentListRow, error) {
	pid, err := safeint.Int32FromInt(postID)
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
		rows, err := queries.ListMediaNewsCommentsFlatAfterID(ctx, db.ListMediaNewsCommentsFlatAfterIDParams{
			MediaNewsID: pid, ID: cur, Limit: limit,
		})
		return mapFlatAfterMediaNewsCommentRows(rows), err
	case flat:
		rows, err := queries.ListMediaNewsCommentsFlat(ctx, db.ListMediaNewsCommentsFlatParams{MediaNewsID: pid, Limit: limit})
		return mapFlatMediaNewsCommentRows(rows), err
	case parentID != nil && cursor != nil:
		cur, err := safeint.Int32FromInt(*cursor)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListMediaNewsCommentRepliesAfterID(ctx, db.ListMediaNewsCommentRepliesAfterIDParams{
			MediaNewsID: pid, ParentCommentID: parentInt4, ID: cur, Limit: limit,
		})
		return mapReplyAfterMediaNewsCommentRows(rows), err
	case parentID != nil:
		rows, err := queries.ListMediaNewsCommentReplies(ctx, db.ListMediaNewsCommentRepliesParams{
			MediaNewsID: pid, ParentCommentID: parentInt4, Limit: limit,
		})
		return mapReplyMediaNewsCommentRows(rows), err
	case cursor != nil:
		cur, err := safeint.Int32FromInt(*cursor)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListMediaNewsCommentRootsAfterID(ctx, db.ListMediaNewsCommentRootsAfterIDParams{
			MediaNewsID: pid, ID: cur, Limit: limit,
		})
		return mapRootAfterMediaNewsCommentRows(rows), err
	default:
		rows, err := queries.ListMediaNewsCommentRoots(ctx, db.ListMediaNewsCommentRootsParams{MediaNewsID: pid, Limit: limit})
		return mapRootMediaNewsCommentRows(rows), err
	}
}

func mapRootMediaNewsCommentRows(rows []db.ListMediaNewsCommentRootsRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapRootAfterMediaNewsCommentRows(rows []db.ListMediaNewsCommentRootsAfterIDRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapReplyMediaNewsCommentRows(rows []db.ListMediaNewsCommentRepliesRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapReplyAfterMediaNewsCommentRows(rows []db.ListMediaNewsCommentRepliesAfterIDRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapFlatMediaNewsCommentRows(rows []db.ListMediaNewsCommentsFlatRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func mapFlatAfterMediaNewsCommentRows(rows []db.ListMediaNewsCommentsFlatAfterIDRow) []mediaNewsCommentListRow {
	out := make([]mediaNewsCommentListRow, len(rows))
	for i, r := range rows {
		out[i] = mediaNewsCommentListRow{
			ID: r.ID, MediaNewsID: r.MediaNewsID, ParentCommentID: r.ParentCommentID, Text: r.Text,
			CreatedAt: r.CreatedAt, ID_2: r.ID_2, ProfileSlug: r.ProfileSlug,
			Username: r.Username, FirstName: r.FirstName, LastName: r.LastName, PhotoUrl: r.PhotoUrl, DisplayName: r.DisplayName,
		}
	}
	return out
}

func commentItemFromListRow(r mediaNewsCommentListRow) CommentItem {
	var parent *int
	if r.ParentCommentID.Valid {
		p := int(r.ParentCommentID.Int32)
		parent = &p
	}
	var createdAt time.Time
	if r.CreatedAt.Valid {
		createdAt = r.CreatedAt.Time
	}
	return CommentItem{
		ID:              int(r.ID),
		MediaNewsID:     int(r.MediaNewsID),
		ParentCommentID: parent,
		Text:            r.Text,
		CreatedAt:       createdAt,
		Author: CommentAuthor{
			ID:          pgconv.FromUUID(r.ID_2),
			ProfileSlug: r.ProfileSlug,
			Username:    pgconv.TextPtr(r.Username),
			FirstName:   pgconv.TextPtr(r.FirstName),
			LastName:    pgconv.TextPtr(r.LastName),
			PhotoURL:    pgconv.TextPtr(r.PhotoUrl),
			DisplayName: pgconv.TextPtr(r.DisplayName),
		},
		Reactions:            profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}},
		ReferencedMovieCards: []any{},
		ReferencedMentions:   []any{},
	}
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
	commentID32, err := safeint.Int32FromInt(commentID)
	if err != nil {
		return CommentItem{}, err
	}
	row, err := db.New(pool).GetMediaNewsCommentByID(ctx, commentID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommentItem{}, ErrCommentNotFound
	}
	if err != nil {
		return CommentItem{}, err
	}
	it := commentItemFromListRow(mediaNewsCommentListRow{
		ID: row.ID, MediaNewsID: row.MediaNewsID, ParentCommentID: row.ParentCommentID, Text: row.Text,
		CreatedAt: row.CreatedAt, ID_2: row.ID_2, ProfileSlug: row.ProfileSlug,
		Username: row.Username, FirstName: row.FirstName, LastName: row.LastName, PhotoUrl: row.PhotoUrl, DisplayName: row.DisplayName,
	})
	if sums, err := reactions.Load(ctx, pool, viewerID, "media_news_comment", []int{commentID}); err != nil {
		return CommentItem{}, err
	} else if s, ok := sums[commentID]; ok {
		it.Reactions = reactionSummaryFromLoad(s)
	}
	replies, err := db.New(pool).CountMediaNewsCommentReplies(ctx, pgtype.Int4{Int32: commentID32, Valid: true})
	if err != nil {
		return CommentItem{}, err
	}
	it.RepliesCount = int(replies)
	it.TotalDescendantsCount = int(replies)
	return it, nil
}
