package reactions

import "testing"

func TestSummaryWithResolvedImageURLs_rustfsProxy(t *testing.T) {
	t.Parallel()
	ConfigureMedia("", "https://r2.example")
	t.Cleanup(func() { ConfigureMedia("", "") })

	s := Summary{
		Counts: []Count{{
			ReactionTypeID: 1,
			Count:          2,
			ImageURL:       "https://old.example/x.gif",
			AssetKey:       "pack/a.gif",
		}},
	}
	got := s.WithResolvedImageURLs()
	if got.Counts[0].ImageURL != "/api/reactions/asset/pack/a.gif" {
		t.Fatalf("image_url=%q", got.Counts[0].ImageURL)
	}
}
