//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestFilmGetByIDNotFound(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 96001)
	resp := h.GET(t, "/api/films/99999999", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestFilmGetByID(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 96002)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 760002, "Film Get By ID", []string{"драма"}, 76002, "Film Dir")

	resp := h.GET(t, fmt.Sprintf("/api/films/%d", filmID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		ID                  int      `json:"id"`
		Title               string   `json:"title"`
		MyCardID            *int     `json:"my_card_id"`
		Genres              []string `json:"genres"`
		AwardBadges         []any    `json:"award_badges"`
		TmdbRecommendations []any    `json:"tmdb_recommendations"`
		WatchProvidersRu    []string `json:"watch_providers_ru"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.ID != filmID || body.Title != "Film Get By ID" {
		t.Fatalf("bad film %+v", body)
	}
	if body.MyCardID == nil {
		t.Fatal("expected my_card_id")
	}
	if body.AwardBadges == nil {
		t.Fatal("award_badges should be present")
	}
	if body.TmdbRecommendations == nil {
		t.Fatal("tmdb_recommendations should be present")
	}
	if body.WatchProvidersRu == nil {
		t.Fatal("watch_providers_ru should be present")
	}
}

func TestFilmCommunityCards(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 96003)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 760003, "Film Cards", []string{"комедия"}, 76003, "Cards Dir")

	resp := h.GET(t, fmt.Sprintf("/api/films/%d/community-cards", filmID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Rating float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) < 1 {
		t.Fatal("expected cards")
	}
}

func TestFilmFollowingRatings(t *testing.T) {
	h := support.New(t)
	viewerID, tok := h.InsertUser(t, 96004)
	followedID, _ := h.InsertUser(t, 96005)
	filmID := support.SeedRatedFilm(t, h.Pool, followedID, 760004, "Film Fol Ratings", []string{"драма"}, 76004, "Fol Dir")
	_, err := h.Pool.Exec(context.Background(), `
INSERT INTO user_subscription (follower_user_id, following_user_id)
VALUES ($1, $2)`, viewerID, followedID)
	if err != nil {
		t.Fatalf("subscription: %v", err)
	}

	resp := h.GET(t, fmt.Sprintf("/api/films/%d/following-ratings", filmID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Rating *float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) != 1 || body.Items[0].Rating == nil {
		t.Fatalf("bad items %+v", body.Items)
	}
}

func TestFilmCollections(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 96006)
	filmA := support.SeedFilm(t, h.Pool, 760005, "Film Coll A", []string{"драма"}, 76005, "Coll Dir")
	filmB := support.SeedFilm(t, h.Pool, 760006, "Film Coll B", []string{"драма"}, 76006, "Coll Dir")
	support.SeedUserCardRating(t, h.Pool, userID, filmA, 760005, 7.0)

	var collID int
	err := h.Pool.QueryRow(context.Background(), `
INSERT INTO collection (slug, kind, title, description, film_count, is_active)
VALUES ($1, 'evergreen', $2, 'desc', 1, true)
RETURNING id`, "go-test-coll", "Go Test Collection").Scan(&collID)
	if err != nil {
		t.Fatalf("collection: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `
INSERT INTO collection_film (collection_id, film_id, sort_order) VALUES ($1, $2, 0)`, collID, filmA)
	if err != nil {
		t.Fatalf("collection_film: %v", err)
	}
	if err := collections.RefreshProgressForFilm(context.Background(), h.Pool, userID, filmA, false); err != nil {
		t.Fatalf("refresh collection progress: %v", err)
	}

	resp := h.GET(t, fmt.Sprintf("/api/films/%d/collections", filmA), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Slug           string `json:"slug"`
			ViewerProgress *struct {
				RatedCount int `json:"rated_count"`
				TotalCount int `json:"total_count"`
			} `json:"viewer_progress"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) != 1 || body.Items[0].Slug != "go-test-coll" {
		t.Fatalf("items %+v", body.Items)
	}
	if body.Items[0].ViewerProgress == nil || body.Items[0].ViewerProgress.RatedCount != 1 {
		t.Fatalf("progress %+v", body.Items[0].ViewerProgress)
	}

	resp = h.GET(t, fmt.Sprintf("/api/films/%d/collections", filmB), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) != 0 {
		t.Fatalf("expected empty, got %+v", body.Items)
	}
}
