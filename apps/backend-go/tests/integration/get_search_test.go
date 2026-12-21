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

func TestSearchMembersExcludesViewer(t *testing.T) {
	h := support.New(t)
	viewerID, tok := h.InsertUser(t, 7601)
	otherID, _ := h.InsertUser(t, 7602)
	_ = support.SeedRatedFilm(t, h.Pool, otherID, 760_200, "Other Film", []string{"драма"}, 1, "Dir")

	resp := h.GET(t, "/api/search/members", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			ID              string `json:"id"`
			MovieCardsCount int    `json:"movie_cards_count"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	seenViewer := false
	var otherFound bool
	for _, item := range body.Items {
		if item.ID == viewerID.String() {
			seenViewer = true
		}
		if item.ID == otherID.String() {
			otherFound = true
			if item.MovieCardsCount < 1 {
				t.Fatalf("cards count %d", item.MovieCardsCount)
			}
		}
	}
	if seenViewer {
		t.Fatal("viewer should not appear in members list")
	}
	if !otherFound {
		t.Fatal("other user not in members list")
	}
}
