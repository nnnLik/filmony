//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPostCardsRAWGGamePersistsAndHydratesCover(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99331)
	ctx := context.Background()

	const cover = "https://example.com/rawg-game-cover.jpeg"
	var gameID int
	err := h.Pool.QueryRow(ctx, `
INSERT INTO game (rawg_id, slug, name, released, background_image)
VALUES (99331001, 'test-rawg-cover', 'RAWG Cover Test', '2024-06-01', $1)
RETURNING id`, cover).Scan(&gameID)
	if err != nil {
		t.Fatalf("insert game: %v", err)
	}
	var catalogID int
	err = h.Pool.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, game_id)
VALUES ('rawg', '99331001', $1)
RETURNING id`, gameID).Scan(&catalogID)
	if err != nil {
		t.Fatalf("insert catalog: %v", err)
	}

	body := fmt.Sprintf(`{
  "catalog_item_id": %d,
  "display_title": "RAWG Cover Test",
  "rating": 8,
  "company": "alone",
  "mood_before": "relax",
  "mood_after": "enjoyed"
}`, catalogID)
	resp := h.POSTJSONAuth(t, "/api/cards", body, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create card %d", resp.StatusCode)
	}
	var created struct {
		ID int `json:"id"`
	}
	decodeJSON(t, resp.Body, &created)
	if created.ID <= 0 {
		t.Fatalf("card id %#v", created)
	}

	resp = h.GET(t, fmt.Sprintf("/api/cards/%d", created.ID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get card %d", resp.StatusCode)
	}
	var detail struct {
		DisplayCoverURL *string `json:"display_cover_url"`
	}
	decodeJSON(t, resp.Body, &detail)
	if detail.DisplayCoverURL == nil || *detail.DisplayCoverURL != cover {
		t.Fatalf("display_cover_url = %#v want %q", detail.DisplayCoverURL, cover)
	}
}
