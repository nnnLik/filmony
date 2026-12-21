package sentryx

import (
	"github.com/getsentry/sentry-go"
)

// CaptureError reports err to Sentry when the SDK is initialized (no-op otherwise).
func CaptureError(err error, tags map[string]string) {
	if err == nil {
		return
	}
	sentry.WithScope(func(scope *sentry.Scope) {
		for k, v := range tags {
			scope.SetTag(k, v)
		}
		scope.SetLevel(sentry.LevelError)
		sentry.CaptureException(err)
	})
}
