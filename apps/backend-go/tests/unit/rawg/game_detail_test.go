package rawg_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
)

func TestGameDetailPreferredDescription(t *testing.T) {
	raw := "Plain synopsis"
	html := "<p>HTML</p>"
	g := rawg.GameDetail{DescriptionRaw: &raw, Description: &html}
	if got := g.PreferredDescription(); got == nil || *got != raw {
		t.Fatalf("wanted raw, got %v", got)
	}
	g2 := rawg.GameDetail{Description: &html}
	if got := g2.PreferredDescription(); got == nil || *got != html {
		t.Fatalf("wanted html fallback, got %v", got)
	}
}
