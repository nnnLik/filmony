//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPublicUserRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, fmt.Sprintf("/api/users/%s", uuid.New()), "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401 got %d", resp.StatusCode)
	}
}

func TestPublicUserProfileAndCards(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 98101)
	viewerID, viewerTok := h.InsertUser(t, 98102)
	_ = viewerID
	filmID := support.SeedFilm(t, h.Pool, 98101001, "Public Profile Film", []string{"драма"}, 98101001, "Director")
	support.SeedUserCardRating(t, h.Pool, ownerID, filmID, 98101001, 8.5)
	support.SeedWatchlistEntry(t, h.Pool, ownerID, fmt.Sprintf("kp:%d", 98101001))

	resp := h.GET(t, fmt.Sprintf("/api/users/%s", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("profile status %d", resp.StatusCode)
	}
	var profile struct {
		ID          string `json:"id"`
		ProfileSlug string `json:"profile_slug"`
		CardsCount  int    `json:"cards_count"`
	}
	decodeJSON(t, resp.Body, &profile)
	if profile.ID != ownerID.String() || profile.ProfileSlug == "" {
		t.Fatalf("bad profile %+v", profile)
	}
	if profile.CardsCount != 1 {
		t.Fatalf("cards_count want 1 got %d", profile.CardsCount)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/cards", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cards status %d", resp.StatusCode)
	}
	var cards struct {
		Items []struct {
			FilmTitle string  `json:"film_title"`
			Rating    float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &cards)
	if len(cards.Items) != 1 || cards.Items[0].FilmTitle == "" {
		t.Fatalf("bad cards %+v", cards)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/watchlist", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("watchlist status %d", resp.StatusCode)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/subscriptions", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("subscriptions status %d", resp.StatusCode)
	}
	var subs struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &subs)
	if len(subs.Items) < 1 {
		t.Fatal("expected subscription list items")
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/stats", ownerID), ownerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats status %d", resp.StatusCode)
	}
	var stats struct {
		TotalMovies int `json:"total_movies"`
		Social      struct {
			MutualSubscriptionsCount int `json:"mutual_subscriptions_count"`
		} `json:"social"`
	}
	decodeJSON(t, resp.Body, &stats)
	if stats.TotalMovies != 1 {
		t.Fatalf("total_movies %d", stats.TotalMovies)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s", uuid.New()), viewerTok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404 got %d", resp.StatusCode)
	}
}
