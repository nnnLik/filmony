package getendpoints

import (
	"fmt"
	"regexp"
	"strings"
)

var paramRE = regexp.MustCompile(`\{([^}:]+)(?::[^}]+)?\}`)

// ResolvePath substitutes template placeholders using ctx (Python _resolve_path parity).
func ResolvePath(template string, ctx ParamContext) (resolved string, skipReason string) {
	vals := ctx.Values
	missing := ""
	out := paramRE.ReplaceAllStringFunc(template, func(m string) string {
		sub := paramRE.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		name := sub[1]
		if v, ok := lookupParam(template, name, vals); ok {
			return v
		}
		if missing == "" {
			missing = name
		}
		return m
	})
	if missing != "" {
		return "", fmt.Sprintf("missing path param: %s", missing)
	}
	if strings.Contains(out, "{") {
		return "", "unresolved path template"
	}
	return out, ""
}

func lookupParam(template, name string, vals map[string]string) (string, bool) {
	switch name {
	case "kinopoisk_id":
		if strings.Contains(template, "/directors/") {
			return pick(vals, "director_kinopoisk_id")
		}
		if strings.Contains(template, "/actors/") {
			return pick(vals, "actor_kinopoisk_id")
		}
		return pick(vals, "kinopoisk_id")
	case "slug":
		if strings.Contains(template, "/genres/") {
			return pick(vals, "genre_slug")
		}
		return pick(vals, "slug")
	case "comment_id":
		if strings.Contains(template, "/feed-posts/") {
			if v, ok := pick(vals, "feed_post_comment_id"); ok {
				return v, true
			}
		}
		return pick(vals, "comment_id")
	default:
		return pick(vals, name)
	}
}

func pick(vals map[string]string, key string) (string, bool) {
	v := vals[key]
	if v == "" {
		return "", false
	}
	return v, true
}
