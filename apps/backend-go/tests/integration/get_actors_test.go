//go:build integration

package integration_test

import (
	"fmt"
	"math/rand"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestActorSummaryAndFilms(t *testing.T) {
	h := support.New(t)
	suffix := rand.Intn(1_000_000)
	actorKP := 733 + suffix
	userA, tokA := h.InsertUser(t, 910001)

	filmKP := 910_001 + suffix
	filmID := support.SeedFilm(t, h.Pool, filmKP, "Actor Film", []string{"драма"}, 1, "Dir")
	personID := support.SeedPerson(t, h.Pool, actorKP, "Леонардо ДиКаприо", "https://example.com/actor.jpg")
	support.SeedFilmActor(t, h.Pool, filmID, personID, "Jack")
	support.SeedUserCardRating(t, h.Pool, userA, filmID, filmKP, 9.0)

	resp := h.GET(t, fmt.Sprintf("/api/actors/%d", actorKP), tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("summary status %d", resp.StatusCode)
	}
	var summary struct {
		Name       string `json:"name"`
		FilmsCount int    `json:"films_count"`
	}
	decodeJSON(t, resp.Body, &summary)
	if summary.Name != "Леонардо ДиКаприо" || summary.FilmsCount != 1 {
		t.Fatalf("summary %+v", summary)
	}

	resp = h.GET(t, fmt.Sprintf("/api/actors/%d/films", actorKP), tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("films status %d", resp.StatusCode)
	}
	var films struct {
		Items []struct {
			FilmID   int      `json:"film_id"`
			Role     *string  `json:"role"`
			MyCardID *int     `json:"my_card_id"`
			Rating   *float64 `json:"rating"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &films)
	if len(films.Items) != 1 {
		t.Fatalf("items len %d", len(films.Items))
	}
	if films.Items[0].FilmID != filmID {
		t.Fatalf("film_id %d", films.Items[0].FilmID)
	}
	if films.Items[0].Role == nil || *films.Items[0].Role != "Jack" {
		t.Fatalf("role %+v", films.Items[0].Role)
	}
	if films.Items[0].MyCardID == nil {
		t.Fatalf("expected my_card_id")
	}
}

func TestActorNotFoundWithoutRatedFilms(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 910003)
	support.SeedPerson(t, h.Pool, 9999, "Lonely Actor", "")
	resp := h.GET(t, "/api/actors/9999", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestActorInvalidKinopoiskID(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 910004)
	resp := h.GET(t, "/api/actors/0", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestActorFilmsInvalidCursor(t *testing.T) {
	h := support.New(t)
	actorKP := 740
	userID, tok := h.InsertUser(t, 910005)
	filmID := support.SeedFilm(t, h.Pool, 910005, "Cursor Film", []string{"драма"}, 1, "Dir")
	personID := support.SeedPerson(t, h.Pool, actorKP, "Actor", "")
	support.SeedFilmActor(t, h.Pool, filmID, personID, "Role")
	support.SeedUserCardRating(t, h.Pool, userID, filmID, 910005, 8.0)
	resp := h.GET(t, fmt.Sprintf("/api/actors/%d/films?cursor=bad", actorKP), tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
