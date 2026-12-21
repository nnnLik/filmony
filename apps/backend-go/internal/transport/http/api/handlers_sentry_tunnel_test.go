package api

import (
	"strings"
	"testing"
)

func TestSentryIngestEnvelopeURL(t *testing.T) {
	u, ok := sentryIngestEnvelopeURL(
		"https://abc@o4510392802017280.ingest.de.sentry.io/4512594300764240",
	)
	if !ok {
		t.Fatal("expected ok")
	}
	for _, part := range []string{"4512594300764240", "abc", "/envelope/"} {
		if !strings.Contains(u, part) {
			t.Fatalf("url %q missing %q", u, part)
		}
	}
}
