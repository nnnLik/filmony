package getendpoints

import (
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
)

// LegacyASGISkipTemplates matches Python _SKIP_TEMPLATES (in-process ASGI only).
var LegacyASGISkipTemplates = map[string]struct{}{
	"/api/feed/global":        {},
	"/api/feed/global/events": {},
}

// SSESkipTemplates skipped on HTTP (long-lived stream).
var SSESkipTemplates = map[string]struct{}{
	"/api/feed/global/events": {},
}

// CollectGETPathTemplates lists GET routes from the native Go API router (+ health).
func CollectGETPathTemplates() []string {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		api.Mount(r, &api.Deps{Logger: slog.Default(), FeedHead: globalhead.New(nil)})
	})

	seen := map[string]struct{}{}
	add := func(p string) {
		if p == "" {
			return
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		seen[p] = struct{}{}
	}

	_ = chi.Walk(r, func(method string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		m := strings.ToUpper(strings.TrimSpace(method))
		if m != "" && m != "GET" && m != "*" {
			return nil
		}
		add(route)
		return nil
	})

	add("/health")
	add("/health/ready")

	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// PathNeedsAuth mirrors Python _path_needs_auth.
func PathNeedsAuth(path string) bool {
	switch path {
	case "/", "/health", "/health/ready":
		return false
	default:
		return true
	}
}
