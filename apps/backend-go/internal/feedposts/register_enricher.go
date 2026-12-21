package feedposts

import "github.com/filmony/filmony/backend-go/internal/profile"

func init() {
	profile.SetFeedPostEnricher(EnrichProfileItems)
}
