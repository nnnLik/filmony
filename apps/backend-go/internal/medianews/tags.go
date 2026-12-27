package medianews

import "strings"

var topicNeedles = []struct {
	needle string
	label  string
}{
	{"трейлер", "Трейлер"},
	{"тизер", "Трейлер"},
	{"teaser", "Трейлер"},
	{"trailer", "Трейлер"},
	{"реклама", "Трейлер"},
}

// SourceDisplayTag returns a short lowercase tag for feed reason lines (mirrors frontend mediaNewsSourceTag).
func SourceDisplayTag(sourceSlug string) string {
	slug := strings.TrimSpace(strings.ToLower(sourceSlug))
	switch slug {
	case "kinopoisk":
		return "kinopoisk"
	case "film_ru":
		return "film.ru"
	case "kg_portal":
		return "kg-portal"
	default:
		return strings.ReplaceAll(slug, "_", "-")
	}
}

func contentTypeLabel(title string) string {
	lower := strings.TrimSpace(strings.ToLower(title))
	for _, rule := range topicNeedles {
		if strings.Contains(lower, rule.needle) {
			return rule.label
		}
	}
	return "Новость"
}

// FeedReasonLines builds optional authenticated context lines for a media news feed card.
func FeedReasonLines(sourceSlug, title string) []string {
	tag := SourceDisplayTag(sourceSlug)
	line1 := contentTypeLabel(title) + " из " + tag
	return []string{line1, "Вы не скрывали этот источник"}
}
