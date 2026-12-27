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

func TestFeedDismissalExcludesCluster(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 88402)
	ctx := context.Background()

	var sourceID int
	if err := h.Pool.QueryRow(ctx, `SELECT id FROM media_rss_source WHERE slug = 'film_ru'`).Scan(&sourceID); err != nil {
		err = h.Pool.QueryRow(ctx, `
INSERT INTO media_rss_source (slug, feed_url) VALUES ('film_ru', 'https://www.film.ru/rss.xml') RETURNING id`).Scan(&sourceID)
		if err != nil {
			t.Fatalf("source: %v", err)
		}
	}
	dismissedID := insertMediaNewsCluster(t, h, sourceID, time.Now().UTC(), "dismiss-88402", "https://www.film.ru/dismiss", "")

	resp := h.POSTJSONAuth(t, "/api/me/feed-dismissals", fmt.Sprintf(`{"target_type":"media_news","target_id":%d}`, dismissedID), tok)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("dismiss %d", resp.StatusCode)
	}
	resp = h.POSTJSONAuth(t, "/api/me/feed-dismissals", fmt.Sprintf(`{"target_type":"media_news","target_id":%d}`, dismissedID), tok)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("repeat dismiss %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/feed/global?kind=news&limit=50", tok)
	page := decodeGlobalFeed(t, resp)
	for _, it := range page.Items {
		if jsonInt(it["id"]) == dismissedID {
			t.Fatalf("dismissed cluster still in feed")
		}
	}
	resp = h.POSTJSONAuth(t, "/api/me/feed-dismissals", `{"target_type":"media_news","target_id":99999999}`, tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing cluster %d", resp.StatusCode)
	}
}
