package filmpalette

import (
	"net/url"
	"strings"
)

var allowedHTTPSHosts = map[string]struct{}{
	"image.tmdb.org":              {},
	"avatars.mds.yandex.net":      {},
	"kinopoiskapiunofficial.tech": {},
	"st.kp.yandex.net":            {},
}

// AllowPosterURL reports whether raw is an allowed poster source (HTTPS allowlist or app-relative /api/ path).
func AllowPosterURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if strings.HasPrefix(raw, "/") {
		return strings.HasPrefix(raw, "/api/")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return false
	}
	if _, ok := allowedHTTPSHosts[host]; ok {
		return true
	}
	if host == "yandex.net" || strings.HasSuffix(host, ".yandex.net") {
		return true
	}
	return false
}
