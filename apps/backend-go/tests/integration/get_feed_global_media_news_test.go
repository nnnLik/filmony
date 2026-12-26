//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestFeedGlobalMediaNews(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 99411)
	ctx := context.Background()

	var sourceID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO media_rss_source (slug, feed_url) VALUES ('film_ru', 'https://www.film.ru/rss.xml')
ON CONFLICT (slug) DO UPDATE SET feed_url = EXCLUDED.feed_url
RETURNING id`).Scan(&sourceID)
	if err != nil {
		t.Fatalf("film_ru source: %v", err)
	}

	var postID int
	err = h.Pool.QueryRow(ctx, `INSERT INTO feed_post (user_id, body) VALUES ($1, 'hello') RETURNING id`, userID).Scan(&postID)
	if err != nil {
		t.Fatalf("feed_post: %v", err)
	}
	var newerAt, olderAt time.Time
	err = h.Pool.QueryRow(ctx, `
SELECT (created_at AT TIME ZONE 'UTC') + interval '2 hours',
       (created_at AT TIME ZONE 'UTC') - interval '2 hours'
FROM feed_post WHERE id = $1`, postID).Scan(&newerAt, &olderAt)
	if err != nil {
		t.Fatalf("cluster sort_at from post: %v", err)
	}
	newerID := insertMediaNewsCluster(t, h, sourceID, newerAt, "medianews-newer-99411", "https://www.film.ru/news/99411-newer", "https://www.film.ru/img/99411-newer.jpg")
	olderID := insertMediaNewsCluster(t, h, sourceID, olderAt, "medianews-older-99411", "https://www.film.ru/news/99411-older", "https://www.film.ru/img/99411-older.jpg")

	resp := h.GET(t, "/api/feed/global?kind=news&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=news %d", resp.StatusCode)
	}
	newsPage := decodeGlobalFeed(t, resp)
	if len(newsPage.Items) < 2 {
		t.Fatalf("kind=news items %+v", newsPage.Items)
	}
	for _, it := range newsPage.Items {
		if kind, _ := it["kind"].(string); kind != "media_news" {
			t.Fatalf("kind=news item kind %v", it["kind"])
		}
	}
	assertMediaNewsFields(t, newsPage.Items[0], "medianews-newer-99411", "https://www.film.ru/news/99411-newer", "https://www.film.ru/img/99411-newer.jpg")
	if jsonInt(newsPage.Items[0]["id"]) != newerID {
		t.Fatalf("kind=news first id %v, want newer %d", newsPage.Items[0]["id"], newerID)
	}

	resp = h.GET(t, "/api/feed/global?kind=all&limit=20", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=all %d", resp.StatusCode)
	}
	allPage := decodeGlobalFeed(t, resp)
	if !feedHasKind(allPage.Items, "media_news") || !feedHasKind(allPage.Items, "feed_post") {
		t.Fatalf("kind=all missing mix %+v", allPage.Items)
	}
	assertAllOrder(t, allPage.Items, newerID, postID, olderID)

	resp = h.GET(t, "/api/feed/global?kind=not_seen&limit=20", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=not_seen %d", resp.StatusCode)
	}
	notSeenPage := decodeGlobalFeed(t, resp)
	if !feedHasKind(notSeenPage.Items, "media_news") {
		t.Fatalf("kind=not_seen missing media_news %+v", notSeenPage.Items)
	}

	resp = h.GET(t, "/api/feed/global?kind=news&limit=1", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=news page1 %d", resp.StatusCode)
	}
	page1 := decodeGlobalFeed(t, resp)
	if len(page1.Items) != 1 {
		t.Fatalf("page1 items %+v", page1.Items)
	}
	if page1.NextCursor == nil || *page1.NextCursor == "" {
		t.Fatalf("page1 next_cursor is null")
	}
	firstID := jsonInt(page1.Items[0]["id"])

	resp = h.GET(t, "/api/feed/global?kind=news&limit=1&cursor="+url.QueryEscape(*page1.NextCursor), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=news page2 %d", resp.StatusCode)
	}
	page2 := decodeGlobalFeed(t, resp)
	if len(page2.Items) != 1 {
		t.Fatalf("page2 items %+v", page2.Items)
	}
	secondID := jsonInt(page2.Items[0]["id"])
	if secondID == firstID {
		t.Fatalf("pagination returned same id %d", firstID)
	}

	resp = h.GET(t, "/api/feed/global?kind=all&exclude_news=true&limit=20", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=all exclude_news %d", resp.StatusCode)
	}
	allNoNews := decodeGlobalFeed(t, resp)
	if feedHasKind(allNoNews.Items, "media_news") {
		t.Fatalf("kind=all exclude_news should not include media_news %+v", allNoNews.Items)
	}

	resp = h.GET(t, "/api/feed/global?kind=news&exclude_news=true&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=news exclude_news %d", resp.StatusCode)
	}
	newsWithExclude := decodeGlobalFeed(t, resp)
	if !feedHasKind(newsWithExclude.Items, "media_news") {
		t.Fatalf("kind=news exclude_news should still return media_news %+v", newsWithExclude.Items)
	}

	resp = h.GET(t, "/api/feed/global?kind=not_seen&exclude_news=true&limit=20", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kind=not_seen exclude_news %d", resp.StatusCode)
	}
	notSeenNoNews := decodeGlobalFeed(t, resp)
	if feedHasKind(notSeenNoNews.Items, "media_news") {
		t.Fatalf("kind=not_seen exclude_news should not include media_news %+v", notSeenNoNews.Items)
	}
}

type globalFeedPage struct {
	Items      []map[string]any `json:"items"`
	NextCursor *string          `json:"next_cursor"`
}

func decodeGlobalFeed(t *testing.T, resp *http.Response) globalFeedPage {
	t.Helper()
	var page globalFeedPage
	decodeJSON(t, resp.Body, &page)
	return page
}

func insertMediaNewsCluster(t *testing.T, h *support.Harness, sourceID int, sortAt time.Time, title, link, imageURL string) int {
	t.Helper()
	ctx := context.Background()
	guid := fmt.Sprintf("guid-%s", title)
	var itemID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO media_news_item (source_id, guid, title, summary, link, image_url, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id`, sourceID, guid, title, "summary "+title, link, imageURL, sortAt).Scan(&itemID)
	if err != nil {
		t.Fatalf("media_news_item %s: %v", title, err)
	}
	var clusterID int
	err = h.Pool.QueryRow(ctx, `
INSERT INTO media_news_cluster (sort_at, canonical_title, canonical_link, primary_image_url, primary_source_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`, sortAt, title, link, imageURL, sourceID).Scan(&clusterID)
	if err != nil {
		t.Fatalf("media_news_cluster %s: %v", title, err)
	}
	_, err = h.Pool.Exec(ctx, `
INSERT INTO media_news_cluster_member (cluster_id, item_id) VALUES ($1, $2)`, clusterID, itemID)
	if err != nil {
		t.Fatalf("media_news_cluster_member %s: %v", title, err)
	}
	return clusterID
}

func assertMediaNewsFields(t *testing.T, item map[string]any, title, link, imageURL string) {
	t.Helper()
	if got, _ := item["title"].(string); got != title {
		t.Fatalf("title %v, want %s", item["title"], title)
	}
	if got, _ := item["link"].(string); got != link {
		t.Fatalf("link %v, want %s", item["link"], link)
	}
	if got, _ := item["source_slug"].(string); got != "film_ru" {
		t.Fatalf("source_slug %v", item["source_slug"])
	}
	if got, _ := item["source_label"].(string); got != "Film.ru" {
		t.Fatalf("source_label %v", item["source_label"])
	}
	if got, _ := item["published_at"].(string); got == "" {
		t.Fatalf("published_at missing")
	}
	if got, _ := item["image_url"].(string); got != imageURL {
		t.Fatalf("image_url %v, want %s", item["image_url"], imageURL)
	}
}

func feedHasKind(items []map[string]any, kind string) bool {
	for _, it := range items {
		if k, _ := it["kind"].(string); k == kind {
			return true
		}
	}
	return false
}

func assertAllOrder(t *testing.T, items []map[string]any, newerID, postID, olderID int) {
	t.Helper()
	newerIdx, postIdx, olderIdx := -1, -1, -1
	for i, it := range items {
		kind, _ := it["kind"].(string)
		id := jsonInt(it["id"])
		switch {
		case kind == "media_news" && id == newerID:
			newerIdx = i
		case kind == "feed_post" && id == postID:
			postIdx = i
		case kind == "media_news" && id == olderID:
			olderIdx = i
		}
	}
	if newerIdx < 0 || postIdx < 0 || olderIdx < 0 {
		t.Fatalf("kind=all missing seeded rows newer=%d post=%d older=%d items=%+v", newerIdx, postIdx, olderIdx, items)
	}
	if !(newerIdx < postIdx && postIdx < olderIdx) {
		t.Fatalf("kind=all order newer=%d post=%d older=%d", newerIdx, postIdx, olderIdx)
	}
}

func jsonInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
