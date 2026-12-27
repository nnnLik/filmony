package feed

import (
	"context"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func fetchGlobalEntries(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	kind GlobalKind,
	excludeOwn bool,
	excludeNews bool,
	limit int,
	cursor *string,
) ([]globalEntry, error) {
	cur := decodeGlobalCursor(cursor)
	q := db.New(pool)
	uid := pgconv.UUID(viewerID)
	lim := int32(limit)

	rows, err := listGlobalFeedRows(ctx, q, kind, excludeOwn, excludeNews, cur, lim, uid)
	if err != nil {
		return nil, err
	}
	out := make([]globalEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, globalEntry{
			kind: r.kind, id: r.id, sortAt: r.sortAt.Time, rank: r.rank,
		})
	}
	return out, nil
}

type feedRow struct {
	kind   string
	id     int
	sortAt pgtype.Timestamptz
	rank   int
}

func curTS(cur *globalEntry) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: cur.sortAt, Valid: true}
}

func curTimestamp(cur *globalEntry) pgtype.Timestamp {
	return pgtype.Timestamp{Time: cur.sortAt, Valid: true}
}

func listGlobalFeedRows(
	ctx context.Context,
	q *db.Queries,
	kind GlobalKind,
	excludeOwn bool,
	excludeNews bool,
	cur *globalEntry,
	limit int32,
	uid pgtype.UUID,
) ([]feedRow, error) {
	hasCur := cur != nil
	switch kind {
	case KindCards:
		return listCardFeedRows(ctx, q, excludeOwn, hasCur, cur, limit, uid)
	case KindPosts:
		return listPostFeedRows(ctx, q, excludeOwn, hasCur, cur, limit, uid)
	case KindNews:
		return listNewsFeedRows(ctx, q, hasCur, cur, limit, uid)
	case KindNotSeen:
		return listNotSeenFeedRows(ctx, q, excludeNews, hasCur, cur, limit, uid)
	default:
		return listAllFeedRows(ctx, q, excludeOwn, excludeNews, hasCur, cur, limit, uid)
	}
}

func listCardFeedRows(ctx context.Context, q *db.Queries, excludeOwn, hasCur bool, cur *globalEntry, limit int32, uid pgtype.UUID) ([]feedRow, error) {
	switch {
	case hasCur && excludeOwn:
		rows, err := q.ListGlobalFeedCardEntriesBeforeCursorExcludeViewer(ctx, db.ListGlobalFeedCardEntriesBeforeCursorExcludeViewerParams{
			Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
		})
		return mapCardBeforeExcl(rows), err
	case hasCur:
		rows, err := q.ListGlobalFeedCardEntriesBeforeCursor(ctx, db.ListGlobalFeedCardEntriesBeforeCursorParams{
			Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id),
		})
		return mapCardBefore(rows), err
	case excludeOwn:
		rows, err := q.ListGlobalFeedCardEntriesExcludeViewer(ctx, db.ListGlobalFeedCardEntriesExcludeViewerParams{Limit: limit, UserID: uid})
		return mapCardExcl(rows), err
	default:
		rows, err := q.ListGlobalFeedCardEntries(ctx, limit)
		return mapCard(rows), err
	}
}

func listPostFeedRows(ctx context.Context, q *db.Queries, excludeOwn, hasCur bool, cur *globalEntry, limit int32, uid pgtype.UUID) ([]feedRow, error) {
	switch {
	case hasCur && excludeOwn:
		rows, err := q.ListGlobalFeedPostEntriesBeforeCursorExcludeViewer(ctx, db.ListGlobalFeedPostEntriesBeforeCursorExcludeViewerParams{
			Limit: limit, CreatedAt: curTimestamp(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
		})
		return mapPostBeforeExcl(rows), err
	case hasCur:
		rows, err := q.ListGlobalFeedPostEntriesBeforeCursor(ctx, db.ListGlobalFeedPostEntriesBeforeCursorParams{
			Limit: limit, CreatedAt: curTimestamp(cur), Column3: int32(cur.rank), ID: int32(cur.id),
		})
		return mapPostBefore(rows), err
	case excludeOwn:
		rows, err := q.ListGlobalFeedPostEntriesExcludeViewer(ctx, db.ListGlobalFeedPostEntriesExcludeViewerParams{Limit: limit, UserID: uid})
		return mapPostExcl(rows), err
	default:
		rows, err := q.ListGlobalFeedPostEntries(ctx, limit)
		return mapPost(rows), err
	}
}

func listNewsFeedRows(ctx context.Context, q *db.Queries, hasCur bool, cur *globalEntry, limit int32, uid pgtype.UUID) ([]feedRow, error) {
	if hasCur {
		rows, err := q.ListGlobalFeedNewsEntriesBeforeCursor(ctx, db.ListGlobalFeedNewsEntriesBeforeCursorParams{
			Limit: limit, SortAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
		})
		return mapNewsBefore(rows), err
	}
	rows, err := q.ListGlobalFeedNewsEntries(ctx, db.ListGlobalFeedNewsEntriesParams{Limit: limit, UserID: uid})
	return mapNews(rows), err
}

func listNotSeenFeedRows(ctx context.Context, q *db.Queries, excludeNews, hasCur bool, cur *globalEntry, limit int32, uid pgtype.UUID) ([]feedRow, error) {
	if excludeNews {
		if hasCur {
			rows, err := q.ListGlobalFeedNotSeenEntriesBeforeCursorNoNews(ctx, db.ListGlobalFeedNotSeenEntriesBeforeCursorNoNewsParams{
				Limit: limit, UserID: uid, CompletedAt: curTS(cur), Column4: int32(cur.rank), ID: int32(cur.id),
			})
			return mapNotSeenBeforeNoNews(rows), err
		}
		rows, err := q.ListGlobalFeedNotSeenEntriesNoNews(ctx, db.ListGlobalFeedNotSeenEntriesNoNewsParams{Limit: limit, UserID: uid})
		return mapNotSeenNoNews(rows), err
	}
	if hasCur {
		rows, err := q.ListGlobalFeedNotSeenEntriesBeforeCursor(ctx, db.ListGlobalFeedNotSeenEntriesBeforeCursorParams{
			Limit: limit, UserID: uid, CompletedAt: curTS(cur), Column4: int32(cur.rank), ID: int32(cur.id),
		})
		return mapNotSeenBefore(rows), err
	}
	rows, err := q.ListGlobalFeedNotSeenEntries(ctx, db.ListGlobalFeedNotSeenEntriesParams{Limit: limit, UserID: uid})
	return mapNotSeen(rows), err
}

func listAllFeedRows(ctx context.Context, q *db.Queries, excludeOwn, excludeNews, hasCur bool, cur *globalEntry, limit int32, uid pgtype.UUID) ([]feedRow, error) {
	if excludeNews {
		switch {
		case hasCur && excludeOwn:
			rows, err := q.ListGlobalFeedAllEntriesBeforeCursorExcludeViewerNoNews(ctx, db.ListGlobalFeedAllEntriesBeforeCursorExcludeViewerNoNewsParams{
				Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
			})
			return mapUnionBeforeExclNoNews(rows), err
		case hasCur:
			rows, err := q.ListGlobalFeedAllEntriesBeforeCursorNoNews(ctx, db.ListGlobalFeedAllEntriesBeforeCursorNoNewsParams{
				Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id),
			})
			return mapUnionBeforeNoNews(rows), err
		case excludeOwn:
			rows, err := q.ListGlobalFeedAllEntriesExcludeViewerNoNews(ctx, db.ListGlobalFeedAllEntriesExcludeViewerNoNewsParams{Limit: limit, UserID: uid})
			return mapUnionExclNoNews(rows), err
		default:
			rows, err := q.ListGlobalFeedAllEntriesNoNews(ctx, limit)
			return mapUnionNoNews(rows), err
		}
	}
	switch {
	case hasCur && excludeOwn:
		rows, err := q.ListGlobalFeedAllEntriesBeforeCursorExcludeViewer(ctx, db.ListGlobalFeedAllEntriesBeforeCursorExcludeViewerParams{
			Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
		})
		return mapUnionBeforeExcl(rows), err
	case hasCur:
		rows, err := q.ListGlobalFeedAllEntriesBeforeCursor(ctx, db.ListGlobalFeedAllEntriesBeforeCursorParams{
			Limit: limit, CompletedAt: curTS(cur), Column3: int32(cur.rank), ID: int32(cur.id), UserID: uid,
		})
		return mapUnionBefore(rows), err
	case excludeOwn:
		rows, err := q.ListGlobalFeedAllEntriesExcludeViewer(ctx, db.ListGlobalFeedAllEntriesExcludeViewerParams{Limit: limit, UserID: uid})
		return mapUnionExcl(rows), err
	default:
		rows, err := q.ListGlobalFeedAllEntries(ctx, db.ListGlobalFeedAllEntriesParams{Limit: limit, UserID: uid})
		return mapUnion(rows), err
	}
}

func feedRowFrom(kind string, rank int32, id int32, sortAt pgtype.Timestamptz) feedRow {
	return feedRow{kind: kind, rank: int(rank), id: int(id), sortAt: sortAt}
}

func mapCard(rows []db.ListGlobalFeedCardEntriesRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapCardExcl(rows []db.ListGlobalFeedCardEntriesExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapCardBefore(rows []db.ListGlobalFeedCardEntriesBeforeCursorRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapCardBeforeExcl(rows []db.ListGlobalFeedCardEntriesBeforeCursorExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapPost(rows []db.ListGlobalFeedPostEntriesRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapPostExcl(rows []db.ListGlobalFeedPostEntriesExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapPostBefore(rows []db.ListGlobalFeedPostEntriesBeforeCursorRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapPostBeforeExcl(rows []db.ListGlobalFeedPostEntriesBeforeCursorExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNews(rows []db.ListGlobalFeedNewsEntriesRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNewsBefore(rows []db.ListGlobalFeedNewsEntriesBeforeCursorRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnion(rows []db.ListGlobalFeedAllEntriesRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionExcl(rows []db.ListGlobalFeedAllEntriesExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionBefore(rows []db.ListGlobalFeedAllEntriesBeforeCursorRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionBeforeExcl(rows []db.ListGlobalFeedAllEntriesBeforeCursorExcludeViewerRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNotSeen(rows []db.ListGlobalFeedNotSeenEntriesRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNotSeenBefore(rows []db.ListGlobalFeedNotSeenEntriesBeforeCursorRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionNoNews(rows []db.ListGlobalFeedAllEntriesNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionExclNoNews(rows []db.ListGlobalFeedAllEntriesExcludeViewerNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionBeforeNoNews(rows []db.ListGlobalFeedAllEntriesBeforeCursorNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapUnionBeforeExclNoNews(rows []db.ListGlobalFeedAllEntriesBeforeCursorExcludeViewerNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNotSeenNoNews(rows []db.ListGlobalFeedNotSeenEntriesNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}

func mapNotSeenBeforeNoNews(rows []db.ListGlobalFeedNotSeenEntriesBeforeCursorNoNewsRow) []feedRow {
	out := make([]feedRow, len(rows))
	for i, r := range rows {
		out[i] = feedRowFrom(r.Kind, r.KindRank, r.Eid, r.SortAt)
	}
	return out
}
