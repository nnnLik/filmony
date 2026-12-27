//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestCatalogFilmsFollowingPreviewAndFilters(t *testing.T) {
	h := support.New(t)
	viewerID, tok := h.InsertUser(t, 88405)
	friendID, _ := h.InsertUser(t, 88406)
	ctx := context.Background()
	_, err := h.Pool.Exec(ctx, `
INSERT INTO user_subscription (id, follower_user_id, following_user_id)
VALUES (gen_random_uuid(), $1, $2)`, viewerID, friendID)
	if err != nil {
		t.Fatalf("subscription: %v", err)
	}
	filmID := support.SeedRatedFilm(t, h.Pool, viewerID, 884051, "Catalog Prev", []string{"Drama"}, 1, "Dir")
	support.SeedUserCardRating(t, h.Pool, friendID, filmID, 884051, 9)

	resp := h.GET(t, "/api/catalog/films?limit=5&include_following_preview=1", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("catalog %d", resp.StatusCode)
	}
	var page struct {
		Items []map[string]any `json:"items"`
	}
	decodeJSON(t, resp.Body, &page)
	var found bool
	for _, it := range page.Items {
		if int(it["film_id"].(float64)) == filmID {
			prev, ok := it["following_raters_preview"].([]any)
			if !ok || len(prev) < 1 {
				t.Fatalf("preview missing on film %d item %+v", filmID, it)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("film %d not in catalog page", filmID)
	}

	resp = h.GET(t, "/api/catalog/films?limit=20&min_following_rating=8", tok)
	decodeJSON(t, resp.Body, &page)
	var minFound bool
	for _, it := range page.Items {
		if int(it["film_id"].(float64)) == filmID {
			minFound = true
		}
	}
	if !minFound {
		t.Fatalf("min_following_rating should include film %d", filmID)
	}
}
