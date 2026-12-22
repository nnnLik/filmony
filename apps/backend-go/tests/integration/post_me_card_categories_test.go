//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMyCardCategoriesEnsureDefaultAndCreate(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99551)

	resp := h.GET(t, "/api/me/card-categories", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d", resp.StatusCode)
	}
	var list struct {
		Items []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &list)
	if len(list.Items) != 1 || list.Items[0].Name != "Основная" {
		t.Fatalf("default shelf %#v", list.Items)
	}

	resp = h.POSTJSONAuth(t, "/api/me/card-categories", `{"name":" Триллеры "}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status %d", resp.StatusCode)
	}
	var created struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		CreatedAt string `json:"created_at"`
	}
	decodeJSON(t, resp.Body, &created)
	if created.ID <= 0 || created.Name != "Триллеры" || created.CreatedAt == "" {
		t.Fatalf("create body %#v", created)
	}

	dup := h.POSTJSONAuth(t, "/api/me/card-categories", `{"name":"Триллеры"}`, tok)
	if dup.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status %d", dup.StatusCode)
	}
}

func TestPatchCardIsFavorite(t *testing.T) {
	h := support.New(t)
	ownerID, tok := h.InsertUser(t, 99552)
	filmID := support.SeedFilm(t, h.Pool, 770552, "Favorite Film", []string{"драма"}, 77552, "Dir")
	cardID := support.SeedUserCardRating(t, h.Pool, ownerID, filmID, 770552, 8)

	resp := h.PATCHJSONAuth(t, fmt.Sprintf("/api/cards/%d", cardID), `{"is_favorite":true}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch favorite %d", resp.StatusCode)
	}
	var detail struct {
		IsFavorite bool `json:"is_favorite"`
	}
	decodeJSON(t, resp.Body, &detail)
	if !detail.IsFavorite {
		t.Fatal("expected favorite true")
	}

	resp = h.PATCHJSONAuth(t, fmt.Sprintf("/api/cards/%d", cardID), `{"is_favorite":false}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch unfavorite %d", resp.StatusCode)
	}
	decodeJSON(t, resp.Body, &detail)
	if detail.IsFavorite {
		t.Fatal("expected favorite false")
	}
}
