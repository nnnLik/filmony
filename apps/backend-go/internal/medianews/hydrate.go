package medianews

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type hydratedCluster struct {
	ID         int
	SortAt     time.Time
	Title      string
	Link       string
	ImageURL   *string
	SourceSlug string
	Summary    string
}

// HydrateClusters loads feed JSON maps for the given cluster ids, preserving order.
func HydrateClusters(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, ids []int) ([]map[string]any, error) {
	if len(ids) == 0 {
		return []map[string]any{}, nil
	}
	rows, err := pool.Query(ctx, `
SELECT c.id, c.sort_at, c.canonical_title, c.canonical_link, c.primary_image_url, s.slug, c.primary_source_id
FROM media_news_cluster c
JOIN media_rss_source s ON s.id = c.primary_source_id
WHERE c.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type clusterRow struct {
		hydratedCluster
		primarySourceID int
	}
	byID := make(map[int]clusterRow, len(ids))
	for rows.Next() {
		var row clusterRow
		if err := rows.Scan(&row.ID, &row.SortAt, &row.Title, &row.Link, &row.ImageURL, &row.SourceSlug, &row.primarySourceID); err != nil {
			return nil, err
		}
		byID[row.ID] = row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			continue
		}
		summary, err := clusterSummary(ctx, pool, row.ID, row.primarySourceID)
		if err != nil {
			return nil, err
		}
		var image any
		if row.ImageURL != nil && *row.ImageURL != "" {
			image = *row.ImageURL
		}
		out = append(out, map[string]any{
			"kind":         "media_news",
			"id":           row.ID,
			"published_at": row.SortAt.UTC().Format(time.RFC3339),
			"title":        row.Title,
			"summary":      summary,
			"image_url":    image,
			"link":         row.Link,
			"source_slug":  row.SourceSlug,
			"source_label": SourceLabel(row.SourceSlug),
		})
	}
	if err := enrichFeedItems(ctx, pool, viewerID, out); err != nil {
		return nil, err
	}
	return out, nil
}

func clusterSummary(ctx context.Context, pool *pgxpool.Pool, clusterID, primarySourceID int) (string, error) {
	var summary string
	err := pool.QueryRow(ctx, `
SELECT i.summary
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1 AND i.source_id = $2
LIMIT 1`, clusterID, primarySourceID).Scan(&summary)
	if err == nil {
		return StripHTML(summary), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	err = pool.QueryRow(ctx, `
SELECT i.summary
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1
LIMIT 1`, clusterID).Scan(&summary)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return StripHTML(summary), nil
}
