//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestCollectionNextFilmSkipsRated(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 88403)
	f1 := support.SeedFilm(t, h.Pool, 884031, "Next Alpha", []string{"Drama"}, 1, "Dir")
	f2 := support.SeedFilm(t, h.Pool, 884032, "Next Beta", []string{"Drama"}, 1, "Dir")
	support.SeedCollection(t, h.Pool, "next-film-88403", "letterboxd", "Next Test", []int{f1, f2})
	support.SeedUserCardRating(t, h.Pool, userID, f1, 884031, 8)

	resp := h.GET(t, "/api/collections/next-film-88403/next-film", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("next-film %d", resp.StatusCode)
	}
	var body map[string]any
	decodeJSON(t, resp.Body, &body)
	if int(body["film_id"].(float64)) != f2 {
		t.Fatalf("film_id %v want %d", body["film_id"], f2)
	}

	resp = h.GET(t, "/api/collections/next-film-88403/next-films?limit=2", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("next-films %d", resp.StatusCode)
	}
	var list struct {
		Items []map[string]any `json:"items"`
	}
	decodeJSON(t, resp.Body, &list)
	if len(list.Items) != 1 || int(list.Items[0]["film_id"].(float64)) != f2 {
		t.Fatalf("next-films %+v", list.Items)
	}

	resp = h.GET(t, "/api/collections/missing-slug-88403/next-film", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing collection %d", resp.StatusCode)
	}
}
