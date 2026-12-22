//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPostCardsAppliesGenresOnCreate(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99301)
	kpID := 770301
	filmID := support.SeedFilm(t, h.Pool, kpID, "Genres Film", []string{"драма"}, 77301, "Dir")

	createBody := fmt.Sprintf(`{
  "film_id": %d,
  "rating": 7,
  "company": "alone",
  "mood_before": "relax",
  "mood_after": "enjoyed",
  "custom_tags": [],
  "genres": ["фантастика", "приключения"]
}`, filmID)
	resp := h.POSTJSONAuth(t, "/api/cards", createBody, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status %d", resp.StatusCode)
	}
	var created struct {
		FilmGenres []string `json:"film_genres"`
	}
	decodeJSON(t, resp.Body, &created)
	if len(created.FilmGenres) != 2 {
		t.Fatalf("film_genres %#v", created.FilmGenres)
	}
}

func TestPatchMeCardCategoryRenameReturnsJSON(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99302)
	resp := h.POSTJSONAuth(t, "/api/me/card-categories", `{"name":"Старое имя"}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create category status %d", resp.StatusCode)
	}
	var cat struct {
		ID int `json:"id"`
	}
	decodeJSON(t, resp.Body, &cat)

	patch := h.PATCHJSONAuth(t, fmt.Sprintf("/api/me/card-categories/%d", cat.ID), `{"name":"Новое имя"}`, tok)
	if patch.StatusCode != http.StatusOK {
		t.Fatalf("rename status %d", patch.StatusCode)
	}
	var renamed struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	decodeJSON(t, patch.Body, &renamed)
	if renamed.ID != cat.ID || renamed.Name != "Новое имя" {
		t.Fatalf("renamed %#v", renamed)
	}
}
