package catalog

import (
	"strings"
)

// NormalizeSearchQuery trims, collapses whitespace, and lowercases (Python catalog_search_query_normalize).
func NormalizeSearchQuery(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(text)), " "))
}
