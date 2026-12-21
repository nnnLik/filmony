package telegram

import (
	"html"
	"strings"
)

// FormatFilmMetaHTMLLine mirrors format_film_meta_html_line.
func FormatFilmMetaHTMLLine(directorName string, countries []string) string {
	var parts []string
	dir := strings.TrimSpace(directorName)
	if dir != "" {
		if len(dir) > 40 {
			dir = strings.TrimSpace(dir[:39]) + "…"
		}
		parts = append(parts, "🎬 "+html.EscapeString(dir))
	}
	for _, c := range countries {
		label := strings.TrimSpace(c)
		if label != "" && len(label) <= 28 {
			parts = append(parts, "🌍 "+html.EscapeString(label))
			break
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ")
}
