//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestTasteDuelSettingDefaultsOffAndPatchEnables(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 88001)

	resp := h.GET(t, "/api/me/taste-duel", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get status %d", resp.StatusCode)
	}
	var body map[string]bool
	decodeJSON(t, resp.Body, &body)
	if body["enabled"] {
		t.Fatal("default enabled")
	}

	patched := h.PATCHJSONAuth(t, "/api/me/taste-duel", `{"enabled":true}`, tok)
	if patched.StatusCode != http.StatusOK {
		t.Fatalf("patch status %d", patched.StatusCode)
	}
	decodeJSON(t, patched.Body, &body)
	if !body["enabled"] {
		t.Fatal("patch did not enable")
	}

	again := h.GET(t, "/api/me/taste-duel", tok)
	decodeJSON(t, again.Body, &body)
	if !body["enabled"] {
		t.Fatal("get after patch still off")
	}
}

func TestTasteDuelRequiresAuth(t *testing.T) {
	h := support.New(t)
	targetID, _ := h.InsertUser(t, 88002)
	resp := h.GET(t, "/api/profile/duel/"+targetID.String(), "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", resp.StatusCode)
	}
}

func TestTasteDuelForbiddenWhenTargetOff(t *testing.T) {
	h := support.New(t)
	_, viewerTok := h.InsertUser(t, 88003)
	targetID, _ := h.InsertUser(t, 88004)

	resp := h.GET(t, "/api/profile/duel/"+targetID.String(), viewerTok)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", resp.StatusCode)
	}
	var body map[string]any
	decodeJSON(t, resp.Body, &body)
	if body["code"] != "taste_duel_disabled" {
		t.Fatalf("body %v", body)
	}
	if _, ok := body["match_percent"]; ok {
		t.Fatal("403 leaked match_percent")
	}
}

func TestTasteDuelSelfAndUnknownTarget(t *testing.T) {
	h := support.New(t)
	viewerID, tok := h.InsertUser(t, 88005)

	self := h.GET(t, "/api/profile/duel/"+viewerID.String(), tok)
	if self.StatusCode != http.StatusBadRequest {
		t.Fatalf("self status %d, want 400", self.StatusCode)
	}

	missing := h.GET(t, "/api/profile/duel/"+uuid.NewString(), tok)
	if missing.StatusCode != http.StatusNotFound {
		t.Fatalf("missing status %d, want 404", missing.StatusCode)
	}
}

func TestTasteDuelMatchPercentAndNoFilmLists(t *testing.T) {
	h := support.New(t)
	viewerID, viewerTok := h.InsertUser(t, 88006)
	targetID, targetTok := h.InsertUser(t, 88007)

	enable := h.PATCHJSONAuth(t, "/api/me/taste-duel", `{"enabled":true}`, targetTok)
	if enable.StatusCode != http.StatusOK {
		t.Fatalf("enable target %d", enable.StatusCode)
	}

	shared := support.SeedFilm(t, h.Pool, 880061, "Shared Film", []string{"drama"}, 1, "Dir")
	mineOnly := support.SeedFilm(t, h.Pool, 880062, "Mine Only", []string{"drama"}, 1, "Dir")
	theirsOnly := support.SeedFilm(t, h.Pool, 880063, "Theirs Only", []string{"drama"}, 1, "Dir")
	support.SeedUserCardRating(t, h.Pool, viewerID, shared, 880061, 9)
	support.SeedUserCardRating(t, h.Pool, viewerID, mineOnly, 880062, 8)
	support.SeedUserCardRating(t, h.Pool, targetID, shared, 880061, 2)
	support.SeedUserCardRating(t, h.Pool, targetID, theirsOnly, 880063, 7)

	_, err := h.Pool.Exec(context.Background(), `
UPDATE film SET poster_url = $2, palette_dominant = '#112233', palette_accent = '#445566', palette_muted = '#778899'
WHERE id = $1`, shared, "https://example.test/poster.jpg")
	if err != nil {
		t.Fatalf("palette: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `
UPDATE user_card SET is_favorite = true WHERE film_id = $1`, shared)
	if err != nil {
		t.Fatalf("favorite: %v", err)
	}

	resp := h.GET(t, "/api/profile/duel/"+targetID.String(), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var raw map[string]json.RawMessage
	decodeJSON(t, resp.Body, &raw)
	for _, banned := range []string{"items", "cards", "films"} {
		if _, ok := raw[banned]; ok {
			t.Fatalf("response has list field %q", banned)
		}
	}

	var body struct {
		MatchPercent      int `json:"match_percent"`
		SharedFilmsCount  int `json:"shared_films_count"`
		ControversialFilm *struct {
			Title       string  `json:"title"`
			MyRating    float64 `json:"my_rating"`
			TheirRating float64 `json:"their_rating"`
			FilmID      *int    `json:"film_id"`
		} `json:"controversial_film"`
		MyPalette    []string `json:"my_palette"`
		TheirPalette []string `json:"their_palette"`
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	if body.SharedFilmsCount != 1 {
		t.Fatalf("shared %d, want 1", body.SharedFilmsCount)
	}
	if body.MatchPercent != 33 {
		t.Fatalf("percent %d, want 33", body.MatchPercent)
	}
	if body.ControversialFilm == nil || body.ControversialFilm.Title != "Shared Film" {
		t.Fatalf("controversial %+v", body.ControversialFilm)
	}
	if body.ControversialFilm.MyRating != 9 || body.ControversialFilm.TheirRating != 2 {
		t.Fatalf("ratings %+v", body.ControversialFilm)
	}
	if len(body.MyPalette) == 0 || len(body.TheirPalette) == 0 {
		t.Fatalf("palettes mine=%v theirs=%v", body.MyPalette, body.TheirPalette)
	}
}
