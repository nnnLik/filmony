package catalog_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/catalog"
)

func TestEffectiveCardCoverURL(t *testing.T) {
	display := "https://example.com/display.jpg"
	film := "https://example.com/film.jpg"
	game := "https://example.com/game.jpg"
	empty := "   "

	if got := catalog.EffectiveCardCoverURL(&display, &film, &game); got == nil || *got != display {
		t.Fatalf("display first: got %v", got)
	}
	if got := catalog.EffectiveCardCoverURL(nil, &film, &game); got == nil || *got != film {
		t.Fatalf("film fallback: got %v", got)
	}
	if got := catalog.EffectiveCardCoverURL(nil, nil, &game); got == nil || *got != game {
		t.Fatalf("game fallback: got %v", got)
	}
	if got := catalog.EffectiveCardCoverURL(&empty, nil, &game); got == nil || *got != game {
		t.Fatalf("skip empty display: got %v", got)
	}
	if got := catalog.EffectiveCardCoverURL(nil, nil, nil); got != nil {
		t.Fatalf("all nil: got %v", got)
	}
}
