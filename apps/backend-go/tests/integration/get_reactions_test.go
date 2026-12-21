//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestReactionsCatalogRequiresAuth(t *testing.T) {
	h := support.New(t)
	support.SeedReactionCatalog(t, h.Pool)
	resp := h.GET(t, "/api/reactions/catalog", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestReactionsCatalogOrderedTabs(t *testing.T) {
	h := support.New(t)
	support.SeedReactionCatalog(t, h.Pool)
	_, tok := h.InsertUser(t, 940)
	resp := h.GET(t, "/api/reactions/catalog", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Tabs []struct {
			CategorySlug string `json:"category_slug"`
			Items        []struct {
				Shortcode string `json:"shortcode"`
			} `json:"items"`
		} `json:"tabs"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Tabs) != 6 {
		t.Fatalf("tabs %d", len(body.Tabs))
	}
	total := 0
	shortcodes := map[string]struct{}{}
	for _, tab := range body.Tabs {
		total += len(tab.Items)
		for _, it := range tab.Items {
			shortcodes[it.Shortcode] = struct{}{}
		}
	}
	if total != 3 {
		t.Fatalf("items %d", total)
	}
	for _, sc := range []string{"a", "b", "c"} {
		if _, ok := shortcodes[sc]; !ok {
			t.Fatalf("missing shortcode %s", sc)
		}
	}
}
