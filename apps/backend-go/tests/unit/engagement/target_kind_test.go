package engagement_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/telegram/engagement"
)

func TestCanonicalReactionTargetKind(t *testing.T) {
	tests := map[string]string{
		"movie_card":         "card",
		"card":               "card",
		"movie_card_comment": "card_comment",
		"card_comment":       "card_comment",
		"feed_post":          "feed_post",
		"feed_post_comment":  "feed_post_comment",
	}
	for in, want := range tests {
		if got := engagement.CanonicalReactionTargetKind(in); got != want {
			t.Fatalf("%q => %q want %q", in, got, want)
		}
	}
}
