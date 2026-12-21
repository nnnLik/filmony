package dbmigrate

import "strings"

// GooseUpSQL returns forward SQL from a migration file.
// Files without goose markers are executed as-is (forward-only migrations).
// When goose markers are present, only the section after "-- +goose Up" until
// "-- +goose Down" (exclusive) is returned so Down migrations are never applied on "up".
func GooseUpSQL(content string) string {
	const upMarker = "-- +goose Up"
	const downMarker = "-- +goose Down"
	if !strings.Contains(content, upMarker) {
		return strings.TrimSpace(content)
	}
	rest := content[strings.Index(content, upMarker)+len(upMarker):]
	if j := strings.Index(rest, downMarker); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest)
}
