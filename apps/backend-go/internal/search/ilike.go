package search

import "strings"

// EscapeILIKEPattern matches services.search.ilike_escape.escape_ilike_pattern.
func EscapeILIKEPattern(term string) string {
	term = strings.ReplaceAll(term, `\`, `\\`)
	term = strings.ReplaceAll(term, `%`, `\%`)
	term = strings.ReplaceAll(term, `_`, `\_`)
	return term
}
