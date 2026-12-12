//go:build integration

package integration_test

import (
	"fmt"
	"math/rand"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestDirectorSummaryAndFilms(t *testing.T) {
	h := support.New(t)
	suffix := rand.Intn(1_000_000)
	directorKP := 66539 + suffix
	userA, tokA := h.InsertUser(t, 91001)
	userB, _ := h.InsertUser(t, 91002)

	filmA := support.SeedFilm(t, h.Pool, 1_000_000+suffix, "Film A", []string{"драма", "криминал"}, directorKP, "Квентин Тарантино")
	filmB := support.SeedFilm(t, h.Pool, 1_000_001+suffix, "Film B", []string{"драма"}, directorKP, "Квентин Тарантино")
	support.SeedFilm(t, h.Pool, 1_000_002+suffix, "Film C unrated", []string{"драма"}, directorKP, "Квентин Тарантино")

	support.SeedUserCardRating(t, h.Pool, userA, filmA, 1_000_000+suffix, 9.0)
	support.SeedUserCardRating(t, h.Pool, userB, filmA, 1_000_000+suffix, 7.0)
	support.SeedUserCardRating(t, h.Pool, userA, filmB, 1_000_001+suffix, 8.0)

	resp := h.GET(t, fmt.Sprintf("/api/directors/%d", directorKP), tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("summary status %d", resp.StatusCode)
	}
	var summary struct {
		Name                string   `json:"name"`
		FilmsCount          int      `json:"films_count"`
		AvgCommunityRating  *float64 `json:"avg_community_rating"`
	}
	decodeJSON(t, resp.Body, &summary)
	if summary.Name != "Квентин Тарантино" || summary.FilmsCount != 2 {
		t.Fatalf("summary %+v", summary)
	}
	if summary.AvgCommunityRating == nil || *summary.AvgCommunityRating != 8.0 {
		t.Fatalf("avg %+v", summary.AvgCommunityRating)
	}

	resp = h.GET(t, fmt.Sprintf("/api/directors/%d/films", directorKP), tokA)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("films status %d", resp.StatusCode)
	}
	var films struct {
		Items []struct {
			FilmID              int      `json:"film_id"`
			RatingsCount        int      `json:"ratings_count"`
			Genres              []string `json:"genres"`
			CommunityAvgRating  *float64 `json:"community_avg_rating"`
			MyCardID            *int     `json:"my_card_id"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &films)
	if len(films.Items) != 2 {
		t.Fatalf("items len %d", len(films.Items))
	}
	if films.Items[0].FilmID != filmA {
		t.Fatalf("order film_a first, got %d", films.Items[0].FilmID)
	}
	if films.Items[0].RatingsCount != 2 || films.Items[0].MyCardID == nil {
		t.Fatalf("film_a stats %+v", films.Items[0])
	}
	if films.Items[0].CommunityAvgRating == nil || *films.Items[0].CommunityAvgRating != 8.0 {
		t.Fatalf("community avg %+v", films.Items[0].CommunityAvgRating)
	}
	if len(films.Items[0].Genres) != 2 {
		t.Fatalf("genres %+v", films.Items[0].Genres)
	}
}

func TestDirectorNotFound(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 91003)
	resp := h.GET(t, "/api/directors/999999", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestDirectorFilmsPagination(t *testing.T) {
	h := support.New(t)
	directorKP := 77777
	userID, tok := h.InsertUser(t, 91004)
	for idx := 0; idx < 3; idx++ {
		fid := support.SeedFilm(t, h.Pool, 2000+idx, fmt.Sprintf("Paginated %d", idx), []string{"драма"}, directorKP, "Paginated Director")
		support.SeedUserCardRating(t, h.Pool, userID, fid, 2000+idx, 8.0)
	}
	resp := h.GET(t, fmt.Sprintf("/api/directors/%d/films?limit=2", directorKP), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page1 status %d", resp.StatusCode)
	}
	var page1 struct {
		Items      []any   `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}
	decodeJSON(t, resp.Body, &page1)
	if len(page1.Items) != 2 || page1.NextCursor == nil {
		t.Fatalf("page1 %+v", page1)
	}
	resp = h.GET(t, fmt.Sprintf("/api/directors/%d/films?limit=2&cursor=%s", directorKP, *page1.NextCursor), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page2 status %d", resp.StatusCode)
	}
	var page2 struct {
		Items []any `json:"items"`
	}
	decodeJSON(t, resp.Body, &page2)
	if len(page2.Items) != 1 {
		t.Fatalf("page2 len %d", len(page2.Items))
	}
}

func TestDirectorFilmsInvalidCursor(t *testing.T) {
	h := support.New(t)
	directorKP := 88888
	userID, tok := h.InsertUser(t, 91005)
	fid := support.SeedFilm(t, h.Pool, 3001, "Cursor Film", []string{"драма"}, directorKP, "Cursor Director")
	support.SeedUserCardRating(t, h.Pool, userID, fid, 3001, 6.0)
	resp := h.GET(t, fmt.Sprintf("/api/directors/%d/films?cursor=bad-cursor", directorKP), tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}