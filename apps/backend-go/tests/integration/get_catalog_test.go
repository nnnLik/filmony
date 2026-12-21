//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func catalogItemIDForFilm(t *testing.T, h *support.Harness, filmID int) int {
	t.Helper()
	var id int
	err := h.Pool.QueryRow(context.Background(), `SELECT id FROM catalog_item WHERE film_id = $1 LIMIT 1`, filmID).Scan(&id)
	if err != nil {
		t.Fatalf("catalog_item for film %d: %v", filmID, err)
	}
	return id
}

func TestCatalogFilmsListRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/catalog/films", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogFilmsListPopularity(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 95001)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 750001, "Catalog List Film", []string{"драма"}, 75001, "Cat Dir")

	resp := h.GET(t, "/api/catalog/films?sort=popularity&limit=50", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			FilmID             int      `json:"film_id"`
			Title              string   `json:"title"`
			RatingsCount       int      `json:"ratings_count"`
			CommunityAvgRating *float64 `json:"community_avg_rating"`
			MyCardID           *int     `json:"my_card_id"`
			Genres             []string `json:"genres"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	var found bool
	for _, it := range body.Items {
		if it.FilmID == filmID {
			found = true
			if it.RatingsCount < 1 {
				t.Fatalf("ratings_count %d", it.RatingsCount)
			}
			if it.MyCardID == nil {
				t.Fatal("expected my_card_id")
			}
			if len(it.Genres) == 0 {
				t.Fatal("expected genres")
			}
			break
		}
	}
	if !found {
		t.Fatalf("film %d not in catalog list", filmID)
	}
}

func TestCatalogFilmsInvalidCursor(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 95002)
	resp := h.GET(t, "/api/catalog/films?cursor=bad", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogItemDetailNotFound(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 95003)
	resp := h.GET(t, "/api/catalog/items/99999999", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogItemDetailOK(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 95004)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 750004, "Catalog Detail Film", []string{"комедия"}, 75004, "Detail Dir")
	catalogID := catalogItemIDForFilm(t, h, filmID)

	resp := h.GET(t, fmt.Sprintf("/api/catalog/items/%d", catalogID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		CatalogItemID int      `json:"catalog_item_id"`
		Kind          string   `json:"kind"`
		Title         string   `json:"title"`
		FilmID        *int     `json:"film_id"`
		MyCardID      *int     `json:"my_card_id"`
		Provider      string   `json:"provider"`
		ExternalID    string   `json:"external_id"`
		Genres        []string `json:"genres"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.CatalogItemID != catalogID || body.Kind != "film" {
		t.Fatalf("bad body %+v", body)
	}
	if body.FilmID == nil || *body.FilmID != filmID {
		t.Fatalf("film_id %+v", body.FilmID)
	}
	if body.MyCardID == nil {
		t.Fatal("missing my_card_id")
	}
	if body.Provider != "kinopoisk" || body.ExternalID != strconv.Itoa(750004) {
		t.Fatalf("provider/ext %+v %q", body.Provider, body.ExternalID)
	}
}

func TestCatalogCommunityCards(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 95005)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 750005, "Community Card Film", []string{"триллер"}, 75005, "Comm Dir")
	catalogID := catalogItemIDForFilm(t, h, filmID)

	resp := h.GET(t, fmt.Sprintf("/api/catalog/items/%d/community-cards", catalogID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			ID     int `json:"id"`
			Author struct {
				ProfileSlug string `json:"profile_slug"`
			} `json:"author"`
			Rating float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) < 1 {
		t.Fatal("expected community cards")
	}
	if body.Items[0].Author.ProfileSlug == "" {
		t.Fatal("missing author profile_slug")
	}
}

func TestCatalogFollowingRatings(t *testing.T) {
	h := support.New(t)
	viewerID, tok := h.InsertUser(t, 95006)
	followedID, _ := h.InsertUser(t, 95007)
	filmID := support.SeedRatedFilm(t, h.Pool, followedID, 750006, "Following Film", []string{"драма"}, 75006, "Fol Dir")
	catalogID := catalogItemIDForFilm(t, h, filmID)
	_, err := h.Pool.Exec(context.Background(), `
INSERT INTO user_subscription (follower_user_id, following_user_id)
VALUES ($1, $2)`, viewerID, followedID)
	if err != nil {
		t.Fatalf("subscription: %v", err)
	}

	resp := h.GET(t, fmt.Sprintf("/api/catalog/items/%d/following-ratings", catalogID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Rating      *float64 `json:"rating"`
			ProfileSlug string   `json:"profile_slug"`
		} `json:"items"`
		ViewerRating *struct {
			Rating *float64 `json:"rating"`
		} `json:"viewer_rating"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) != 1 {
		t.Fatalf("items %+v", body.Items)
	}
	if body.Items[0].Rating == nil || *body.Items[0].Rating != 8.0 {
		t.Fatalf("rating %+v", body.Items[0].Rating)
	}
}
