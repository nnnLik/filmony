package feed_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/feed"
)

func TestValidDismissTarget(t *testing.T) {
	if !feed.ValidDismissTarget(feed.DismissTargetMediaNews) {
		t.Fatal("media_news should be valid")
	}
	if feed.ValidDismissTarget("feed_post") {
		t.Fatal("feed_post should be invalid")
	}
}
