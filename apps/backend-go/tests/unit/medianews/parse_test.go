package medianews_test

import (
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/internal/medianews"
)

func TestStripHTMLRemovesTagsAndUnescapes(t *testing.T) {
	got := medianews.StripHTML(`<p>Hello &amp; <b>world</b></p>`)
	if got != "Hello & world" {
		t.Fatalf("StripHTML = %q, want %q", got, "Hello & world")
	}
}

func TestStripHTMLUnclosedVideoTag(t *testing.T) {
	raw := `На Rotten Tomatoes — 100%: <figure> <video width="1920" height="1080"`
	got := medianews.StripHTML(raw)
	want := "На Rotten Tomatoes — 100%:"
	if got != want {
		t.Fatalf("StripHTML = %q, want %q", got, want)
	}
}

func TestParseFeedPublishedAtFromPubDate(t *testing.T) {
	body := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Test</title>
    <item>
      <title>Дата публикации</title>
      <link>https://example.test/news/1</link>
      <guid>guid-date-1</guid>
      <pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate>
      <description>Текст &amp;amp; ещё</description>
    </item>
  </channel>
</rss>`)
	items, err := medianews.ParseFeed(body)
	if err != nil {
		t.Fatalf("ParseFeed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	want := time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)
	if !items[0].PublishedAt.Equal(want) {
		t.Fatalf("PublishedAt = %v, want %v", items[0].PublishedAt, want)
	}
	if items[0].Summary != "Текст & ещё" {
		t.Fatalf("Summary = %q, want %q", items[0].Summary, "Текст & ещё")
	}
}
