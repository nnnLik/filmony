package mentions

import "strings"

// SlugsFromBody returns lowercased profile_slug tokens from ⟦@slug⟧ in text (deduped, order preserved).
func SlugsFromBody(body string) []string {
	matches := mentionTokenRE.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	for _, m := range matches {
		raw := strings.TrimSpace(m[1])
		if raw == "" || !slugRE.MatchString(raw) {
			continue
		}
		lower := strings.ToLower(raw)
		if _, ok := seen[lower]; ok {
			continue
		}
		seen[lower] = struct{}{}
		out = append(out, lower)
	}
	return out
}
