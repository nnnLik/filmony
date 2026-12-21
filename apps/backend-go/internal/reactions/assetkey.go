package reactions

import (
	"path"
	"strings"

	"github.com/filmony/filmony/backend-go/internal/consts/reactiontabs"
)

var allowedAssetSuffix = map[string]struct{}{
	"png": {}, "gif": {}, "webp": {}, "jpg": {}, "jpeg": {},
}

// IsSafeAssetKey mirrors utils.reaction_asset_key.is_safe_reaction_asset_key.
func IsSafeAssetKey(key string) bool {
	k := strings.TrimSpace(strings.TrimLeft(key, "/"))
	parts := strings.Split(k, "/")
	if len(parts) != 3 {
		return false
	}
	root, slug, fname := parts[0], parts[1], parts[2]
	if root != "reactions" {
		return false
	}
	if !categorySlugAllowed(slug) {
		return false
	}
	if fname == "" || strings.Contains(fname, "..") || strings.Contains(fname, "/") || strings.Contains(fname, "\\") {
		return false
	}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(fname), "."))
	if ext == "" {
		return false
	}
	_, ok := allowedAssetSuffix[ext]
	return ok
}

func categorySlugAllowed(slug string) bool {
	for _, tab := range reactiontabs.Order {
		if tab.Slug == slug {
			return true
		}
	}
	return false
}
