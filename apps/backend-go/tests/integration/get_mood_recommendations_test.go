//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMoodRecommendationsUnknownMood400(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 930021)
	resp := h.GET(t, "/api/recommendations/mood?mood=sleepy", tok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestMoodRecommendationsEmptyOK(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 930022)
	resp := h.GET(t, "/api/recommendations/mood?mood=laugh&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.Items == nil {
		t.Fatal("items should be empty array, not null")
	}
}

func TestMoodRecommendationsExcludeRatedAndPreferWatchlist(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 930023)
	ratedID := support.SeedRatedFilm(t, h.Pool, userID, 880001, "Rated Comedy", []string{"комедия"}, 1, "Dir")
	watchFilm := support.SeedFilm(t, h.Pool, 880002, "Watch Comedy", []string{"комедия"}, 1, "Dir")
	support.SeedPlannedFilmCard(t, h.Pool, userID, watchFilm, 880002, "")
	catalogFilm := support.SeedFilm(t, h.Pool, 880003, "Catalog Comedy", []string{"комедия"}, 1, "Dir")
	for i := 0; i < 5; i++ {
		rater, _ := h.InsertUser(t, int64(930030+i))
		support.SeedUserCardRating(t, h.Pool, rater, catalogFilm, 880003, 8)
	}
	resp := h.GET(t, "/api/recommendations/mood?mood=laugh&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			FilmID int    `json:"film_id"`
			Source string `json:"source"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) == 0 {
		t.Fatal("expected recommendations")
	}
	if body.Items[0].FilmID != watchFilm || body.Items[0].Source != "watchlist" {
		t.Fatalf("watchlist should come first, got %+v", body.Items[0])
	}
	for _, item := range body.Items {
		if item.FilmID == ratedID {
			t.Fatal("rated film must be excluded")
		}
	}
}
