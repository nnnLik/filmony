package medianews

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
func PollAllSources(ctx context.Context, pool *pgxpool.Pool) error {
	sources, err := loadEnabledSources(ctx, pool)
	if err != nil {
		return err
	}
	for i, src := range sources {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := pollSource(ctx, pool, src); err != nil {
			return err
		}
		if i < len(sources)-1 {
			if err := sleepBetweenSources(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadEnabledSources(ctx context.Context, pool *pgxpool.Pool) ([]rssSource, error) {
	rows, err := pool.Query(ctx, `
SELECT id, slug, feed_url, enabled, etag, last_modified, backoff_until
FROM media_rss_source
WHERE enabled = true
ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]rssSource, 0)
	for rows.Next() {
		var src rssSource
		if err := rows.Scan(&src.ID, &src.Slug, &src.FeedURL, &src.Enabled, &src.ETag, &src.LastModified, &src.BackoffUntil); err != nil {
			return nil, err
		}
		out = append(out, src)
	}
	return out, rows.Err()
}

func pollSource(ctx context.Context, pool *pgxpool.Pool, src rssSource) error {
	now := time.Now().UTC()
	if !src.Enabled {
		return nil
	}
	if src.BackoffUntil != nil && now.Before(*src.BackoffUntil) {
		return nil
	}

	etag := deref(src.ETag)
	lastMod := deref(src.LastModified)
	res, err := fetchFeed(ctx, src.FeedURL, etag, lastMod)
	if err != nil {
		return markSourceError(ctx, pool, src.ID, err.Error(), false)
	}

	switch res.Status {
	case http.StatusNotModified:
		_, err := pool.Exec(ctx, `
UPDATE media_rss_source SET last_polled_at = now() WHERE id = $1`, src.ID)
		return err
	case http.StatusOK:
		return ingestOK(ctx, pool, src.ID, res)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return markSourceError(ctx, pool, src.ID, fmt.Sprintf("http %d", res.Status), true)
	default:
		return markSourceError(ctx, pool, src.ID, fmt.Sprintf("http %d", res.Status), false)
	}
}

func ingestOK(ctx context.Context, pool *pgxpool.Pool, sourceID int, res fetchResult) error {
	items, err := parseFeed(res.Body)
	if err != nil {
		return markSourceError(ctx, pool, sourceID, err.Error(), false)
	}
	for _, parsed := range items {
		itemID, inserted, err := upsertItem(ctx, pool, sourceID, parsed)
		if err != nil {
			return markSourceError(ctx, pool, sourceID, err.Error(), false)
		}
		if !inserted {
			continue
		}
		if err := clusterNewItem(ctx, pool, newsItem{
			ID:          itemID,
			SourceID:    sourceID,
			Title:       parsed.Title,
			Link:        parsed.Link,
			ImageURL:    parsed.ImageURL,
			PublishedAt: parsed.PublishedAt,
		}); err != nil {
			return markSourceError(ctx, pool, sourceID, err.Error(), false)
		}
	}
	_, err = pool.Exec(ctx, `
UPDATE media_rss_source
SET etag = $2,
    last_modified = $3,
    last_polled_at = now(),
    last_success_at = now(),
    last_error = NULL,
    backoff_until = NULL
WHERE id = $1`, sourceID, nullIfEmpty(res.ETag), nullIfEmpty(res.LastModified))
	return err
}

func upsertItem(ctx context.Context, pool *pgxpool.Pool, sourceID int, item ParsedItem) (int, bool, error) {
	var image any
	if strings.TrimSpace(item.ImageURL) != "" {
		image = item.ImageURL
	}
	var id int
	err := pool.QueryRow(ctx, `
INSERT INTO media_news_item (source_id, guid, title, summary, link, image_url, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (source_id, guid) DO NOTHING
RETURNING id`, sourceID, item.GUID, item.Title, item.Summary, item.Link, image, item.PublishedAt).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func markSourceError(ctx context.Context, pool *pgxpool.Pool, sourceID int, lastError string, backoff bool) error {
	if backoff {
		_, err := pool.Exec(ctx, `
UPDATE media_rss_source
SET last_error = $2,
    last_polled_at = now(),
    backoff_until = now() + interval '45 minutes'
WHERE id = $1`, sourceID, lastError)
		return err
	}
	_, err := pool.Exec(ctx, `
UPDATE media_rss_source
SET last_error = $2,
    last_polled_at = now()
WHERE id = $1`, sourceID, lastError)
	return err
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

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
