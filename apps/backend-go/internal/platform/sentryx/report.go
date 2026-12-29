package sentryx

import (
	"context"
	"errors"

	"github.com/getsentry/sentry-go"
)

// ShouldReport returns false for errors that are normal request lifecycle noise
// (client disconnect, deadline) and should not become Sentry issues.
func ShouldReport(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}

// CaptureError reports err to Sentry when the SDK is initialized (no-op otherwise).
func CaptureError(err error, tags map[string]string) {
	if !ShouldReport(err) {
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
