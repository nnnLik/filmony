//go:build integration

package integration_test

import (
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestFranchiseSummaryAndFilms(t *testing.T) {
	h := support.New(t)
	suffix := rand.Intn(1_000_000)
	franchise := fmt.Sprintf("kp_franchise:%d", 301+suffix)
	userA, tokA := h.InsertUser(t, 92001)
	userB, _ := h.InsertUser(t, 92002)

	filmA := support.SeedFranchiseFilm(t, h.Pool, 301+suffix, "Franchise Root", franchise, []string{"фантастика"})
	filmB := support.SeedFranchiseFilm(t, h.Pool, 500_001+suffix, "Franchise Sequel", franchise, []string{"фантастика"})
	support.SeedFranchiseFilm(t, h.Pool, 500_002+suffix, "Franchise Unrated", franchise, []string{"фантастика"})

	support.SeedUserCardRating(t, h.Pool, userA, filmA, 301+suffix, 9.0)
	support.SeedUserCardRating(t, h.Pool, userB, filmA, 301+suffix, 7.0)
	support.SeedUserCardRating(t, h.Pool, userA, filmB, 500_001+suffix, 8.0)

	path := "/api/franchises/" + url.PathEscape(franchise)
	resp := h.GET(t, path, tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("summary status %d", resp.StatusCode)
	}
	var summary struct {
		Label              string   `json:"label"`
		FilmsCount         int      `json:"films_count"`
		AvgCommunityRating *float64 `json:"avg_community_rating"`
	}
	decodeJSON(t, resp.Body, &summary)
	if summary.Label != "Franchise Root" || summary.FilmsCount != 2 {
		t.Fatalf("summary %+v", summary)
	}
	if summary.AvgCommunityRating == nil || *summary.AvgCommunityRating != 8.0 {
		t.Fatalf("avg %+v", summary.AvgCommunityRating)
	}

	resp = h.GET(t, path+"/films", tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("films status %d", resp.StatusCode)
	}
	var films struct {
		Items []struct {
			FilmID       int `json:"film_id"`
			RatingsCount int `json:"ratings_count"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &films)
	if len(films.Items) != 2 {
		t.Fatalf("items len %d", len(films.Items))
	}
	if films.Items[0].FilmID != filmA {
		t.Fatalf("order film_a first, got %d", films.Items[0].FilmID)
	}
	if films.Items[0].RatingsCount != 2 {
		t.Fatalf("ratings_count %d", films.Items[0].RatingsCount)
	}
}

func TestFranchiseNotFound(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 92003)
	resp := h.GET(t, "/api/franchises/kp_franchise%3A999999999", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
