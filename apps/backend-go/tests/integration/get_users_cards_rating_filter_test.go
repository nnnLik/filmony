//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"sort"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestUserCardsRatingRangeFilter(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 98301)
	_, viewerTok := h.InsertUser(t, 98302)
	_ = ownerTok

	ratings := []struct {
		kpID   int
		title  string
		rating float64
	}{
		{98301001, "Rating Filter A", 0.5},
		{98301002, "Rating Filter B", 1.5},
		{98301003, "Rating Filter C", 2.0},
		{98301004, "Rating Filter D", 8.0},
	}
	for _, c := range ratings {
		filmID := support.SeedFilm(t, h.Pool, c.kpID, c.title, []string{"драма"}, c.kpID, "Director")
		support.SeedUserCardRating(t, h.Pool, ownerID, filmID, c.kpID, c.rating)
	}

	resp := h.GET(t, fmt.Sprintf("/api/users/%s/cards?rating_min=2&rating_max=3", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("range status %d", resp.StatusCode)
	}
	var rangePage struct {
		Items []struct {
			Rating float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &rangePage)
	if len(rangePage.Items) != 1 || rangePage.Items[0].Rating != 2.0 {
		t.Fatalf("rating_min=2&rating_max=3 want only 2.0, got %+v", rangePage.Items)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/cards?rating_max=2", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("max status %d", resp.StatusCode)
	}
	var maxPage struct {
		Items []struct {
			Rating float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &maxPage)
	if len(maxPage.Items) != 2 {
		t.Fatalf("rating_max=2 want 2 cards, got %+v", maxPage.Items)
	}
	got := []float64{maxPage.Items[0].Rating, maxPage.Items[1].Rating}
	sort.Float64s(got)
	want := []float64{0.5, 1.5}
	if got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("rating_max=2 want %v, got %v", want, got)
	}
}
