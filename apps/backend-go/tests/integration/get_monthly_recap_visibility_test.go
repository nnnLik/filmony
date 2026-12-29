package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMonthlyRecapActivityDaysAndVisibility(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 994001)
	_, strangerTok := h.InsertUser(t, 994002)

	year, month := monthlyrecap.PreviousCompleteMonth(time.Now().UTC())
	mid, _ := monthlyrecap.MonthBounds(year, month)
	dayA := mid.AddDate(0, 0, 5).UTC()
	dayB := mid.AddDate(0, 0, 12).UTC()

	filmA := support.SeedFilm(t, h.Pool, 99400101, "Recap A", []string{"драма"}, 9940011, "Dir A")
	filmB := support.SeedFilm(t, h.Pool, 99400102, "Recap B", []string{"комедия"}, 9940012, "Dir B")
	for _, pair := range []struct {
		filmID int
		url    string
	}{
		{filmA, "https://cdn.test/poster-a.jpg"},
		{filmB, "https://cdn.test/poster-b.jpg"},
	} {
		_, err := h.Pool.Exec(context.Background(), `UPDATE film SET poster_url = $2 WHERE id = $1`, pair.filmID, pair.url)
		if err != nil {
			t.Fatalf("poster_url: %v", err)
		}
	}
	cardA := support.SeedUserCardRating(t, h.Pool, ownerID, filmA, 99400101, 8.0)
	filmC := support.SeedFilm(t, h.Pool, 99400103, "Recap C", []string{"боевик"}, 9940013, "Dir C")
	var err error
	_, err = h.Pool.Exec(context.Background(), `UPDATE film SET poster_url = $2 WHERE id = $1`, filmC, "https://cdn.test/poster-c.jpg")
	if err != nil {
		t.Fatalf("poster_url c: %v", err)
	}
	cardB := support.SeedUserCardRating(t, h.Pool, ownerID, filmB, 99400102, 7.5)
	cardC := support.SeedUserCardRating(t, h.Pool, ownerID, filmC, 99400103, 9.0)
	_, err = h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardA, dayA)
	if err != nil {
		t.Fatalf("completed_at a: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardB, dayB)
	if err != nil {
		t.Fatalf("completed_at b: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardC, dayB)
	if err != nil {
		t.Fatalf("completed_at c: %v", err)
	}

	ownerResp := h.GET(t, fmt.Sprintf("/api/me/recap/%d/%d", year, month), ownerTok)
	if ownerResp.StatusCode != http.StatusOK {
		t.Fatalf("owner recap: got %d, want 200", ownerResp.StatusCode)
	}
	var ownerBody struct {
		ActivityDays []struct {
			Date  string `json:"date"`
			Count int    `json:"count"`
		} `json:"activity_days"`
		CoverPosters []string `json:"cover_posters"`
		IsHidden     bool     `json:"is_hidden"`
	}
	if err := json.NewDecoder(ownerResp.Body).Decode(&ownerBody); err != nil {
		t.Fatal(err)
	}
	if ownerBody.IsHidden {
		t.Fatal("expected is_hidden false initially")
	}
	if ownerBody.CoverPosters == nil {
		t.Fatal("expected cover_posters present")
	}
	if len(ownerBody.CoverPosters) != 3 {
		t.Fatalf("cover_posters len: got %d, want 3", len(ownerBody.CoverPosters))
	}
	if len(ownerBody.ActivityDays) != 2 {
		t.Fatalf("activity_days len: got %d, want 2", len(ownerBody.ActivityDays))
	}
	wantA, wantB := dayA.Format("2006-01-02"), dayB.Format("2006-01-02")
	if ownerBody.ActivityDays[0].Date != wantA || ownerBody.ActivityDays[0].Count != 1 {
		t.Fatalf("day A: %+v", ownerBody.ActivityDays[0])
	}
	if ownerBody.ActivityDays[1].Date != wantB || ownerBody.ActivityDays[1].Count != 2 {
		t.Fatalf("day B: %+v", ownerBody.ActivityDays[1])
	}

	pubPath := fmt.Sprintf("/api/users/%s/recap/%d/%d", ownerID, year, month)
	pubResp := h.GET(t, pubPath, "")
	if pubResp.StatusCode != http.StatusOK {
		t.Fatalf("public recap: got %d, want 200", pubResp.StatusCode)
	}

	hidePath := fmt.Sprintf("/api/me/recap/%d/%d/visibility", year, month)
	hideResp := h.PATCHJSONAuth(t, hidePath, `{"hidden":true}`, ownerTok)
	if hideResp.StatusCode != http.StatusNoContent {
		t.Fatalf("hide: got %d, want 204", hideResp.StatusCode)
	}

	strangerResp := h.GET(t, pubPath, strangerTok)
	if strangerResp.StatusCode != http.StatusNotFound {
		t.Fatalf("stranger after hide: got %d, want 404", strangerResp.StatusCode)
	}

	ownerAfter := h.GET(t, fmt.Sprintf("/api/me/recap/%d/%d", year, month), ownerTok)
	if ownerAfter.StatusCode != http.StatusOK {
		t.Fatalf("owner after hide: got %d", ownerAfter.StatusCode)
	}
	var hiddenBody struct {
		IsHidden bool `json:"is_hidden"`
	}
	if err := json.NewDecoder(ownerAfter.Body).Decode(&hiddenBody); err != nil {
		t.Fatal(err)
	}
	if !hiddenBody.IsHidden {
		t.Fatal("owner should see is_hidden true")
	}

	unhideResp := h.PATCHJSONAuth(t, hidePath, `{"hidden":false}`, ownerTok)
	if unhideResp.StatusCode != http.StatusNoContent {
		t.Fatalf("unhide: got %d, want 204", unhideResp.StatusCode)
	}
	restored := h.GET(t, pubPath, strangerTok)
	if restored.StatusCode != http.StatusOK {
		t.Fatalf("public after unhide: got %d, want 200", restored.StatusCode)
	}
}
