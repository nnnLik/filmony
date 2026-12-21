package reactions

import "testing"

func TestTargetKindsForLoad(t *testing.T) {
	got := targetKindsForLoad("movie_card")
	if len(got) != 2 || got[0] != "movie_card" || got[1] != "card" {
		t.Fatalf("movie_card kinds %v", got)
	}
	if kinds := targetKindsForLoad("feed_post"); len(kinds) != 1 || kinds[0] != "feed_post" {
		t.Fatalf("feed_post kinds %v", kinds)
	}
}
