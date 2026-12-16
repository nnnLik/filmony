//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func postMeWatchlistAuth(t *testing.T, h *support.Harness, body, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, h.Server.URL+"/api/me/watchlist", strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post watchlist: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestPostMeWatchlistCreateFilm(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 97101)
	kpID := 770101
	filmID := support.SeedFilm(t, h.Pool, kpID, "Watchlist Create Film", []string{"драма"}, 77101, "Dir")

	resp := postMeWatchlistAuth(t, h, fmt.Sprintf(`{"film_id":%d}`, filmID), tok)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var item struct {
		EntryID           int    `json:"entry_id"`
		CardID            string `json:"card_id"`
		WatchTag          string `json:"watch_tag"`
		Title             string `json:"title"`
		FilmID            *int   `json:"film_id"`
		PlannedUserCardID *int   `json:"planned_user_card_id"`
	}
	decodeJSON(t, resp.Body, &item)
	wantCard := fmt.Sprintf("kp:%d", kpID)
	if item.CardID != wantCard {
		t.Fatalf("card_id %q want %q", item.CardID, wantCard)
	}
	if item.WatchTag != "watch_later" {
		t.Fatalf("watch_tag %q", item.WatchTag)
	}
	if item.FilmID == nil || *item.FilmID != filmID {
		t.Fatalf("film_id %+v", item.FilmID)
	}
	if item.PlannedUserCardID == nil || *item.PlannedUserCardID < 1 {
		t.Fatalf("planned_user_card_id %+v", item.PlannedUserCardID)
	}
	if item.Title != "Watchlist Create Film" {
		t.Fatalf("title %q", item.Title)
	}
	if item.EntryID < 1 {
		t.Fatalf("entry_id %d", item.EntryID)
	}

	dup := postMeWatchlistAuth(t, h, fmt.Sprintf(`{"film_id":%d}`, filmID), tok)
	if dup.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status %d", dup.StatusCode)
	}
}

func TestPostMeWatchlistCreateRejectsRatedCard(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 97102)
	kpID := 770102
	filmID := support.SeedFilm(t, h.Pool, kpID, "Already Rated", []string{"драма"}, 77102, "Dir")
	support.SeedUserCardRating(t, h.Pool, userID, filmID, kpID, 8.0)

	resp := postMeWatchlistAuth(t, h, fmt.Sprintf(`{"film_id":%d}`, filmID), tok)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status %d want 409", resp.StatusCode)
	}
}