//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestGetCardRAWGGameDescriptionFromRAWG(t *testing.T) {
	const rawgID = 99332001
	const synopsis = "Ghostly mayhem in Bikini Bottom."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":              rawgID,
			"description_raw": synopsis,
		})
	}))
	t.Cleanup(srv.Close)

	rg := rawg.NewClient(srv.URL, "test-key")
	h := support.New(t, support.WithCatalogProviderClients(nil, rg))
	userID, tok := h.InsertUser(t, 99332)
	ctx := context.Background()

	var gameID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO game (rawg_id, slug, name, released, background_image)
VALUES ($1, 'rawg-desc-test', 'RAWG Desc Test', '2024-01-01', 'https://example.com/cover.jpg')
RETURNING id`, rawgID).Scan(&gameID)
	if err != nil {
		t.Fatalf("insert game: %v", err)
	}
	var catalogID int
	err = h.Pool.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, game_id)
VALUES ('rawg', $1, $2)
RETURNING id`, fmt.Sprint(rawgID), gameID).Scan(&catalogID)
	if err != nil {
		t.Fatalf("insert catalog: %v", err)
	}
	var catUser int
	err = h.Pool.QueryRow(ctx, `INSERT INTO user_card_category (user_id, name) VALUES ($1, 'Основная') RETURNING id`, userID).Scan(&catUser)
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	var cardID int
	err = h.Pool.QueryRow(ctx, `
INSERT INTO user_card (
  user_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id, display_title, is_planned, completed_at
) VALUES ($1, $2, 'rawg', $3, 8, 'alone', 'relax', 'enjoyed', '', $4, 'RAWG Desc Test', false, now())
RETURNING id`, userID, catalogID, catUser, fmt.Sprint(rawgID)).Scan(&cardID)
	if err != nil {
		t.Fatalf("insert card: %v", err)
	}

	resp := h.GET(t, fmt.Sprintf("/api/cards/%d", cardID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get card %d", resp.StatusCode)
	}
	var body struct {
		FilmShortDescription *string `json:"film_short_description"`
		FilmDescription      *string `json:"film_description"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.FilmDescription == nil || *body.FilmDescription != synopsis {
		t.Fatalf("film_description = %#v want %q", body.FilmDescription, synopsis)
	}
	if body.FilmShortDescription == nil || *body.FilmShortDescription != synopsis {
		t.Fatalf("film_short_description = %#v", body.FilmShortDescription)
	}
}
