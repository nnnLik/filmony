package sentryx

import (
	"net/http"

	sentryhttp "github.com/getsentry/sentry-go/http"
)

// HTTPWrap returns a middleware wrapper for the root HTTP handler when Sentry is enabled.
func HTTPWrap(enabled bool) func(http.Handler) http.Handler {
	if !enabled {
		return nil
	}
	handler := sentryhttp.New(sentryhttp.Options{
		Repanic:         false,
		WaitForDelivery: false,
	})
	return handler.Handle
}
