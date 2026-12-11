//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestSearchRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/search?q=ab", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestSearchSuggestionsRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/search/suggestions", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestSearchRejectsShortQueryAfterTrim(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 7101)
	resp := h.GET(t, "/api/search?q=%20%20a%20%20", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}