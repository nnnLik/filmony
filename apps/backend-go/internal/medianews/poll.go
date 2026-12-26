package medianews

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

const sourceGap = 2 * time.Second

type rssSource struct {
	ID           int
	Slug         string
	FeedURL      string
	Enabled      bool
	ETag         *string
	LastModified *string
	BackoffUntil *time.Time
}

// PollAllSources fetches enabled RSS sources in id order and stores new items.
// The bool is true when at least one item was newly inserted (not duplicate guid).
func PollAllSources(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	sources, err := loadEnabledSources(ctx, pool)
	if err != nil {
		return false, err
	}
	var changed bool
	for i, src := range sources {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		srcChanged, err := pollSource(ctx, pool, src)
		if err != nil {
			return false, err
		}
		changed = changed || srcChanged
		if i < len(sources)-1 {
			if err := sleepBetweenSources(ctx); err != nil {
				return false, err
			}
		}
	}
	return changed, nil
}

func loadEnabledSources(ctx context.Context, pool *pgxpool.Pool) ([]rssSource, error) {
	rows, err := db.New(pool).ListEnabledMediaRSSSources(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]rssSource, 0, len(rows))
	for _, row := range rows {
		var backoff *time.Time
		if row.BackoffUntil.Valid {
			t := row.BackoffUntil.Time
			backoff = &t
		}
		out = append(out, rssSource{
			ID: int(row.ID), Slug: row.Slug, FeedURL: row.FeedUrl, Enabled: row.Enabled,
			ETag: pgconv.TextPtr(row.Etag), LastModified: pgconv.TextPtr(row.LastModified), BackoffUntil: backoff,
		})
	}
	return out, nil
}

func pollSource(ctx context.Context, pool *pgxpool.Pool, src rssSource) (bool, error) {
	now := time.Now().UTC()
	if !src.Enabled {
		return false, nil
	}
	if src.BackoffUntil != nil && now.Before(*src.BackoffUntil) {
		return false, nil
	}

	etag := deref(src.ETag)
	lastMod := deref(src.LastModified)
	res, err := fetchFeed(ctx, src.FeedURL, etag, lastMod)
	if err != nil {
		return false, markSourceError(ctx, pool, src.ID, err.Error(), false)
	}

	switch res.Status {
	case http.StatusNotModified:
		return false, db.New(pool).TouchMediaRSSSourceLastPolled(ctx, int32(src.ID))
	case http.StatusOK:
		return ingestOK(ctx, pool, src.ID, res)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return false, markSourceError(ctx, pool, src.ID, fmt.Sprintf("http %d", res.Status), true)
	default:
		return false, markSourceError(ctx, pool, src.ID, fmt.Sprintf("http %d", res.Status), false)
	}
}

func ingestOK(ctx context.Context, pool *pgxpool.Pool, sourceID int, res fetchResult) (bool, error) {
	items, err := parseFeed(res.Body)
	if err != nil {
		return false, markSourceError(ctx, pool, sourceID, err.Error(), false)
	}
	var changed bool
	for _, parsed := range items {
		itemID, inserted, err := upsertItem(ctx, pool, sourceID, parsed)
		if err != nil {
			return false, markSourceError(ctx, pool, sourceID, err.Error(), false)
		}
		if !inserted {
			continue
		}
		changed = true
		if err := clusterNewItem(ctx, pool, newsItem{
			ID:          itemID,
			SourceID:    sourceID,
			Title:       parsed.Title,
			Link:        parsed.Link,
			ImageURL:    parsed.ImageURL,
			PublishedAt: parsed.PublishedAt,
		}); err != nil {
			return false, markSourceError(ctx, pool, sourceID, err.Error(), false)
		}
	}
	return changed, db.New(pool).UpdateMediaRSSSourceAfterSuccessfulPoll(ctx, db.UpdateMediaRSSSourceAfterSuccessfulPollParams{
		ID:           int32(sourceID),
		Etag:         optionalText(res.ETag),
		LastModified: optionalText(res.LastModified),
	})
}

func upsertItem(ctx context.Context, pool *pgxpool.Pool, sourceID int, item ParsedItem) (int, bool, error) {
	var image any
	if strings.TrimSpace(item.ImageURL) != "" {
		image = item.ImageURL
	}
	id32, err := db.New(pool).InsertMediaNewsItem(ctx, db.InsertMediaNewsItemParams{
		SourceID:    int32(sourceID),
		Guid:        item.GUID,
		Title:       item.Title,
		Summary:     item.Summary,
		Link:        item.Link,
		ImageUrl:    optionalTextFromAny(image),
		PublishedAt: pgtype.Timestamptz{Time: item.PublishedAt, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return int(id32), true, nil
}

func markSourceError(ctx context.Context, pool *pgxpool.Pool, sourceID int, lastError string, backoff bool) error {
	q := db.New(pool)
	errText := pgtype.Text{String: lastError, Valid: true}
	if backoff {
		return q.UpdateMediaRSSSourceErrorWithBackoff(ctx, db.UpdateMediaRSSSourceErrorWithBackoffParams{
			ID: int32(sourceID), LastError: errText,
		})
	}
	return q.UpdateMediaRSSSourceError(ctx, db.UpdateMediaRSSSourceErrorParams{
		ID: int32(sourceID), LastError: errText,
	})
}

func sleepBetweenSources(ctx context.Context) error {
	t := time.NewTimer(sourceGap)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optionalText(s string) pgtype.Text {
	s = strings.TrimSpace(s)
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func optionalTextFromAny(v any) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	if s, ok := v.(string); ok {
		return optionalText(s)
	}
	return pgtype.Text{}
}
