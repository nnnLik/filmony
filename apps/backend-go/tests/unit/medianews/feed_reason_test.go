package medianews_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/medianews"
)

func TestFeedReasonLinesTrailer(t *testing.T) {
	lines := medianews.FeedReasonLines("kg_portal", "Новый трейлер фильма")
	if lines[0] != "Трейлер из kg-portal" {
		t.Fatalf("line0 %q", lines[0])
	}
}
