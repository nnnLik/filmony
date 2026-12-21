package reactions

import "strings"

// ResolveMediaURL matches utils.reaction_urls.resolve_reaction_media_url.
func ResolveMediaURL(assetKey *string, imageURLFallback, publicBase, rustfsInternal string) string {
	keyRaw := ""
	if assetKey != nil {
		keyRaw = strings.TrimSpace(*assetKey)
	}
	internal := strings.TrimRight(strings.TrimSpace(rustfsInternal), "/")
	if internal != "" && keyRaw != "" {
		safeKey := strings.TrimLeft(keyRaw, "/")
		return "/api/reactions/asset/" + safeKey
	}
	base := strings.TrimRight(strings.TrimSpace(publicBase), "/")
	if base != "" && keyRaw != "" {
		return base + "/" + strings.TrimLeft(keyRaw, "/")
	}
	return imageURLFallback
}
