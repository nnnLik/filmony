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

func TestFilmResolveKinopoiskURLUsesDBWithoutUpstream(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 96100)
	const kpID = 761100
	title := "Resolve DB First Film"
	filmID := support.SeedFilm(t, h.Pool, kpID, title, []string{"драма"}, 76110, "Resolve Dir")

	body := fmt.Sprintf(`{"url":"https://www.kinopoisk.ru/film/%d/"}`, kpID)
	resp := h.POSTJSONAuth(t, "/api/films/resolve", body, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var resolved struct {
		ID        int     `json:"id"`
		Title     string  `json:"title"`
		PosterURL *string `json:"poster_url"`
	}
	decodeJSON(t, resp.Body, &resolved)
	if resolved.ID != filmID {
		t.Fatalf("film id want %d got %d", filmID, resolved.ID)
	}
	if resolved.Title != title {
		t.Fatalf("title want %q got %q", title, resolved.Title)
	}
}

func TestCatalogResolveByURLKinopoiskUsesDBWithoutUpstream(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 96101)
	const kpID = 761101
	title := "Catalog Resolve DB First"
	filmID := support.SeedFilm(t, h.Pool, kpID, title, []string{"комедия"}, 76111, "Catalog Dir")

	body := fmt.Sprintf(`{"url":"https://www.kinopoisk.ru/series/%d/"}`, kpID)
	resp := h.POSTJSONAuth(t, "/api/catalog/resolve-by-url", body, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var resolved struct {
		CatalogItemID int    `json:"catalog_item_id"`
		Provider      string `json:"provider"`
		Kind          string `json:"kind"`
		Title         string `json:"title"`
		Film          struct {
			ID int `json:"id"`
		} `json:"film"`
	}
	decodeJSON(t, resp.Body, &resolved)
	if resolved.Provider != "kinopoisk" || resolved.Kind != "film" {
		t.Fatalf("bad provider/kind %+v", resolved)
	}
	if resolved.Film.ID != filmID {
		t.Fatalf("film id want %d got %d", filmID, resolved.Film.ID)
	}
	if resolved.CatalogItemID <= 0 {
		t.Fatal("missing catalog_item_id")
	}
	if resolved.Title != title {
		t.Fatalf("title want %q got %q", title, resolved.Title)
	}
	ext := strconv.Itoa(kpID)
	var dbExt string
	err := h.Pool.QueryRow(context.Background(), `
SELECT external_id FROM catalog_item WHERE id = $1`, resolved.CatalogItemID).Scan(&dbExt)
	if err != nil {
		t.Fatalf("catalog_item lookup: %v", err)
	}
	if dbExt != ext {
		t.Fatalf("external_id want %q got %q", ext, dbExt)
	}
}
