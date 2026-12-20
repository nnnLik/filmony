package medianews

import (
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mmcdole/gofeed"
)

var (
	htmlTagRe         = regexp.MustCompile(`(?is)<[^>]*>`)
	htmlUnclosedTagRe = regexp.MustCompile(`(?is)<[^>]*$`)
	htmlImgSrcRe      = regexp.MustCompile(`(?is)<img[^>]+src\s*=\s*["']([^"']+)["']`)
	spaceRe           = regexp.MustCompile(`\s+`)
)

// ParsedItem is a normalized RSS entry ready to upsert.
type ParsedItem struct {
	GUID        string
	Title       string
	Summary     string
	Link        string
	ImageURL    string
	PublishedAt time.Time
}

// StripHTML removes tags, unescapes entities, collapses whitespace, and trims.
func StripHTML(s string) string {
	if s == "" {
		return ""
	}
	for i := 0; i < 4 && strings.Contains(s, "<"); i++ {
		s = htmlTagRe.ReplaceAllString(s, " ")
		s = htmlUnclosedTagRe.ReplaceAllString(s, "")
		if idx := strings.LastIndex(s, "<"); idx >= 0 {
			s = strings.TrimSpace(s[:idx])
		}
	}
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// ParseFeed parses RSS/Atom bytes into normalized items.
func ParseFeed(body []byte) ([]ParsedItem, error) {
	return parseFeed(body)
}

func parseFeed(body []byte) ([]ParsedItem, error) {
	parser := gofeed.NewParser()
	feed, err := parser.ParseString(string(body))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]ParsedItem, 0, len(feed.Items))
	for _, item := range feed.Items {
		if item == nil {
			continue
		}
		parsed, ok := parseItem(item, now)
		if !ok {
			continue
		}
		out = append(out, parsed)
	}
	return out, nil
}

func parseItem(item *gofeed.Item, now time.Time) (ParsedItem, bool) {
	guid := strings.TrimSpace(item.GUID)
	link := strings.TrimSpace(item.Link)
	if guid == "" {
		guid = link
	}
	title := strings.TrimSpace(item.Title)
	if guid == "" || title == "" || link == "" {
		return ParsedItem{}, false
	}
	published := now
	if item.PublishedParsed != nil {
		published = item.PublishedParsed.UTC()
	} else if item.UpdatedParsed != nil {
		published = item.UpdatedParsed.UTC()
	}
	raw := item.Description
	if strings.TrimSpace(raw) == "" {
		raw = item.Content
	}
	return ParsedItem{
		GUID:        clip(guid, 2048),
		Title:       title,
		Summary:     StripHTML(raw),
		Link:        clip(link, 2048),
		ImageURL:    clip(itemImageURL(item), 2048),
		PublishedAt: published,
	}, true
}

func itemImageURL(item *gofeed.Item) string {
	for _, enc := range item.Enclosures {
		if enc == nil {
			continue
		}
		u := strings.TrimSpace(enc.URL)
		if u == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(enc.Type)), "image/") || looksLikeImageURL(u) {
			return u
		}
	}
	if src := firstImgSrc(item.Description); src != "" {
		return src
	}
	return firstImgSrc(item.Content)
}

func firstImgSrc(htmlBody string) string {
	m := htmlImgSrcRe.FindStringSubmatch(htmlBody)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(m[1]))
}

func looksLikeImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		u = &url.URL{Path: raw}
	}
	ext := strings.ToLower(path.Ext(u.Path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif", ".bmp", ".svg":
		return true
	}
	lower := strings.ToLower(raw)
	return strings.Contains(lower, ".jpg") || strings.Contains(lower, ".jpeg") ||
		strings.Contains(lower, ".png") || strings.Contains(lower, ".webp") ||
		strings.Contains(lower, ".gif")
}

func clip(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	cut := s[:n]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}
