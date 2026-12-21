//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestDirectorsCatalogIndex(t *testing.T) {
	h := support.New(t)
	suffix := 42
	directorKP := 60000 + suffix
	userID, tok := h.InsertUser(t, 93001)
	support.SeedRatedFilm(t, h.Pool, userID, 700000+suffix, "Browse Film", []string{"драма"}, directorKP, "Browse Director")

	resp := h.GET(t, "/api/directors", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			KinopoiskID int `json:"kinopoisk_id"`
			FilmsCount  int `json:"films_count"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	var match int
	for _, item := range body.Items {
		if item.KinopoiskID == directorKP && item.FilmsCount >= 1 {
			match++
		}
	}
	if match != 1 {
		t.Fatalf("director %d not found in %+v", directorKP, body.Items)
	}
}

func TestGenresCatalogAndFilms(t *testing.T) {
	h := support.New(t)
	genre := "фантастика"
	slug := genreslug.Slug(genre)
	userID, tok := h.InsertUser(t, 93101)
	filmID := support.SeedRatedFilm(t, h.Pool, userID, 800042, "Sci Fi Browse", []string{genre, "приключения"}, 70042, "Genre Director")

	resp := h.GET(t, "/api/genres", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("genres status %d", resp.StatusCode)
	}
	var index struct {
		Items []struct {
			Slug string `json:"slug"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &index)
	found := false
	for _, item := range index.Items {
		if item.Slug == slug {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("slug %q not in index", slug)
	}

	resp = h.GET(t, fmt.Sprintf("/api/genres/%s", slug), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("summary status %d", resp.StatusCode)
	}
	var summary struct {
		Genre string `json:"genre"`
	}
	decodeJSON(t, resp.Body, &summary)
	if summary.Genre != genre {
		t.Fatalf("genre %q", summary.Genre)
	}

	resp = h.GET(t, fmt.Sprintf("/api/genres/%s/films", slug), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("films status %d", resp.StatusCode)
	}
	var films struct {
		Items []struct {
			FilmID int `json:"film_id"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &films)
	ok := false
	for _, it := range films.Items {
		if it.FilmID == filmID {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatalf("film %d not in list", filmID)
	}
}
