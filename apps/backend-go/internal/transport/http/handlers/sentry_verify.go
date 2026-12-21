package handlers

import (
	"errors"
	"net/http"

	"github.com/getsentry/sentry-go"
)

// SentryVerify sends a test error to Sentry (development only).
func SentryVerify(w http.ResponseWriter, _ *http.Request) {
	err := errors.New("filmony sentry verification")
	sentry.CaptureException(err)
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "verification error sent to Sentry when SENTRY_DSN is configured",
	})
}
