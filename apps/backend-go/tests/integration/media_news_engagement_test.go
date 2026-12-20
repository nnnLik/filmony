//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMediaNewsEngagement(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99412)
	ctx := context.Background()
	support.SeedReactionCatalog(t, h.Pool)

	var sourceID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO media_rss_source (slug, feed_url) VALUES ('film_ru', 'https://www.film.ru/rss.xml')
ON CONFLICT (slug) DO UPDATE SET feed_url = EXCLUDED.feed_url
RETURNING id`).Scan(&sourceID)
	if err != nil {
		t.Fatalf("film_ru source: %v", err)
	}

	sortAt := time.Now().UTC().Truncate(time.Second)
	clusterID := insertMediaNewsCluster(t, h, sourceID, sortAt, "medianews-engage-99412", "https://www.film.ru/news/99412", "https://www.film.ru/img/99412.jpg")

	var reactionTypeID int
	err = h.Pool.QueryRow(ctx, `SELECT id FROM reaction_type ORDER BY id LIMIT 1`).Scan(&reactionTypeID)
	if err != nil {
		t.Fatalf("reaction type: %v", err)
	}

	resp := h.POSTJSONAuth(t, "/api/reactions", fmt.Sprintf(
		`{"target_kind":"media_news","target_id":%d,"reaction_type_id":%d}`, clusterID, reactionTypeID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reaction %d", resp.StatusCode)
	}

	resp = h.POSTJSONAuth(t, fmt.Sprintf("/api/media-news/%d/comments", clusterID), `{"text":"news comment"}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("comment %d", resp.StatusCode)
	}

	resp = h.GET(t, fmt.Sprintf("/api/media-news/%d", clusterID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail %d", resp.StatusCode)
	}
	var detail map[string]any
	decodeJSON(t, resp.Body, &detail)
	if kind, _ := detail["kind"].(string); kind != "media_news" {
		t.Fatalf("kind %v", detail["kind"])
	}
	if jsonInt(detail["id"]) != clusterID {
		t.Fatalf("id %v", detail["id"])
	}
	if jsonInt(detail["comments_count"]) != 1 {
		t.Fatalf("comments_count %v", detail["comments_count"])
	}
	rx, ok := detail["reactions"].(map[string]any)
	if !ok {
		t.Fatalf("reactions %T", detail["reactions"])
	}
	counts, _ := rx["counts"].([]any)
	if len(counts) == 0 {
		t.Fatalf("reaction counts empty %+v", rx)
	}
	preview, ok := detail["comments_preview"].([]any)
	if !ok || len(preview) != 1 {
		t.Fatalf("comments_preview %+v", detail["comments_preview"])
	}
}
