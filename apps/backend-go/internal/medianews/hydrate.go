package medianews

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	id32, err := safeint.Int32s(ids)
	if err != nil {
		return nil, err
	}
	sqlRows, err := db.New(pool).ListHydratedMediaNewsClustersByIDs(ctx, id32)
	if err != nil {
		return nil, err
	}
	type clusterRow struct {
		hydratedCluster
		primarySourceID int
	}
	byID := make(map[int]clusterRow, len(ids))
	for _, row := range sqlRows {
		sortAt := row.SortAt.Time
		if !row.SortAt.Valid {
			sortAt = time.Time{}
		}
		byID[int(row.ID)] = clusterRow{
			hydratedCluster: hydratedCluster{
				ID: int(row.ID), SortAt: sortAt, Title: row.CanonicalTitle, Link: row.CanonicalLink,
				ImageURL: pgconv.TextPtr(row.PrimaryImageUrl), SourceSlug: row.Slug,
			},
			primarySourceID: int(row.PrimarySourceID),
		}
	}

	out := make([]map[string]any, 0, len(ids))
	q := db.New(pool)
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			continue
		}
		summary, err := clusterSummary(ctx, q, row.ID, row.primarySourceID)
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

func clusterSummary(ctx context.Context, q *db.Queries, clusterID, primarySourceID int) (string, error) {
	clusterID32, err := safeint.Int32FromInt(clusterID)
	if err != nil {
		return "", err
	}
	sourceID32, err := safeint.Int32FromInt(primarySourceID)
	if err != nil {
		return "", err
	}
	summary, err := q.GetMediaNewsClusterPrimarySourceSummary(ctx, db.GetMediaNewsClusterPrimarySourceSummaryParams{
		ClusterID: clusterID32,
		SourceID:  sourceID32,
	})
	if err == nil {
		return StripHTML(summary), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	summary, err = q.GetMediaNewsClusterAnySummary(ctx, clusterID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return StripHTML(summary), nil
}
