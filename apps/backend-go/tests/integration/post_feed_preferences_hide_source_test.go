//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestHideFeedSourceExcludesNews(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 88401)
	ctx := context.Background()

	var sourceID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO media_rss_source (slug, feed_url) VALUES ('film_ru', 'https://www.film.ru/rss.xml')
ON CONFLICT (slug) DO UPDATE SET feed_url = EXCLUDED.feed_url
RETURNING id`).Scan(&sourceID)
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	now := time.Now().UTC()
	hiddenID := insertMediaNewsCluster(t, h, sourceID, now, "hide-me-88401", "https://www.film.ru/hide", "")
	_ = insertMediaNewsCluster(t, h, sourceID, now.Add(-time.Hour), "visible-88401", "https://www.film.ru/visible", "")

	resp := h.POSTJSONAuth(t, "/api/me/feed-preferences/sources/film_ru/hide", "", tok)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("hide %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/feed/global?kind=news&limit=20", tok)
	page := decodeGlobalFeed(t, resp)
	for _, it := range page.Items {
		if jsonInt(it["id"]) == hiddenID {
			t.Fatalf("hidden cluster still in feed")
		}
	}
	resp = h.POSTJSONAuth(t, "/api/me/feed-preferences/sources/unknown_slug/hide", "", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown slug %d", resp.StatusCode)
	}
}
