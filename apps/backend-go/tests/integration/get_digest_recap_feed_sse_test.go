package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMonthlyRecapNotFoundWithoutActivity(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 993001)
	resp := h.GET(t, "/api/me/recap/latest", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: got %d, want 404", resp.StatusCode)
	}
}

func TestMonthlyRecapLatestWithPriorMonthActivity(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 993002)
	filmID := support.SeedFilm(t, h.Pool, 99300201, "Recap Film", []string{"драма"}, 9930021, "Director R")
	_, err := h.Pool.Exec(context.Background(), `UPDATE film SET film_length = 142 WHERE id = $1`, filmID)
	if err != nil {
		t.Fatalf("set film_length: %v", err)
	}
	cardID := support.SeedUserCardRating(t, h.Pool, userID, filmID, 99300201, 8.5)

	year, month := monthlyrecap.PreviousCompleteMonth(time.Now().UTC())
	mid, _ := monthlyrecap.MonthBounds(year, month)
	completedAt := mid.AddDate(0, 0, 10).UTC()
	_, err = h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardID, completedAt)
	if err != nil {
		t.Fatalf("set completed_at: %v", err)
	}

	achID := support.SeedAchievement(t, h.Pool, "test-marathon-recap", "marathon", "director-marathon", 1, 5, "director_marathon_count")
	support.UnlockAchievement(t, h.Pool, userID, achID)
	_, err = h.Pool.Exec(context.Background(),
		`UPDATE user_achievement SET unlocked_at = $3, unlock_context = $4::json WHERE user_id = $1 AND achievement_id = $2`,
		userID, achID, completedAt, `{"director_name":"Director R"}`,
	)
	if err != nil {
		t.Fatalf("marathon unlock: %v", err)
	}

	resp := h.GET(t, "/api/me/recap/latest", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: got %d, want 200", resp.StatusCode)
	}
	var body struct {
		TotalRated        int     `json:"total_rated"`
		Year              int     `json:"year"`
		Month             int     `json:"month"`
		LongestFilmLength *int    `json:"longest_film_length"`
		LongestFilmTitle  *string `json:"longest_film_title"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.TotalRated < 1 {
		t.Fatalf("total_rated: got %d", body.TotalRated)
	}
	if body.Year != year || body.Month != month {
		t.Fatalf("period: got %d-%d, want %d-%d", body.Year, body.Month, year, month)
	}
	if body.LongestFilmLength == nil || *body.LongestFilmLength != 142 {
		got := -1
		if body.LongestFilmLength != nil {
			got = *body.LongestFilmLength
		}
		t.Fatalf("longest_film_length: got %d, want 142", got)
	}
	if body.LongestFilmTitle == nil || *body.LongestFilmTitle != "Recap Film" {
		got := ""
		if body.LongestFilmTitle != nil {
			got = *body.LongestFilmTitle
		}
		t.Fatalf("longest_film_title: got %q, want %q", got, "Recap Film")
	}
}

func TestGlobalFeedHeadVersionFromBroker(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 993011)

	v0 := readFeedHeadVersion(t, h, tok)
	if v0 != 0 {
		t.Fatalf("initial head version: got %d, want 0", v0)
	}
	// Harness shares FeedHead via server deps — bump through a second request path is not exposed;
	// integration only checks field presence until POST ports bump on writes.
}

func readFeedHeadVersion(t *testing.T, h *support.Harness, tok string) int {
	t.Helper()
	resp := h.GET(t, "/api/feed/global?limit=1", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("global feed: %d", resp.StatusCode)
	}
	var body struct {
		FeedHeadVersion int `json:"feed_head_version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.FeedHeadVersion
}
