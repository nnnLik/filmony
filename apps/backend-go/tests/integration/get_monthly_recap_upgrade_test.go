package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMonthlyRecapUpgradeCompareContrastHistory(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 994101)

	filmIDs := make([]int, 0, 8)
	for i := 0; i < 8; i++ {
		id := support.SeedFilm(t, h.Pool, 99410100+i, fmt.Sprintf("Upgrade %d", i), []string{"драма"}, 9941010+i, "Dir")
		_, err := h.Pool.Exec(context.Background(), `UPDATE film SET rating_kinopoisk = $2 WHERE id = $1`, id, 6.0+float64(i%3))
		if err != nil {
			t.Fatalf("rating_kinopoisk: %v", err)
		}
		filmIDs = append(filmIDs, id)
	}

	setCompleted := func(cardID int, at time.Time) {
		t.Helper()
		_, err := h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardID, at)
		if err != nil {
			t.Fatalf("completed_at: %v", err)
		}
	}

	prevCard := support.SeedUserCardRating(t, h.Pool, ownerID, filmIDs[0], 99410100, 7.0)
	setCompleted(prevCard, time.Date(2025, 12, 10, 12, 0, 0, 0, time.UTC))

	oldCard := support.SeedUserCardRating(t, h.Pool, ownerID, filmIDs[1], 99410101, 8.0)
	setCompleted(oldCard, time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC))

	for i := 0; i < 5; i++ {
		card := support.SeedUserCardRating(t, h.Pool, ownerID, filmIDs[2+i], 99410102+i, 8.0)
		setCompleted(card, time.Date(2026, 1, 4+i, 12, 0, 0, 0, time.UTC))
	}

	resp := h.GET(t, "/api/me/recap/2026/1", ownerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("january recap: got %d, want 200", resp.StatusCode)
	}
	var body struct {
		TotalRated              int  `json:"total_rated"`
		PrevTotalRated          *int `json:"prev_total_rated"`
		VsPreviousTotalRated    *int `json:"vs_previous_total_rated"`
		IsReturnMonth           bool `json:"is_return_month"`
		IsRecordMonth           bool `json:"is_record_month"`
		DaysSincePreviousRating *int `json:"days_since_previous_rating"`
		RatingContrast          *struct {
			ComparedCount int `json:"compared_count"`
		} `json:"rating_contrast"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.TotalRated != 5 {
		t.Fatalf("total_rated=%d, want 5", body.TotalRated)
	}
	if body.PrevTotalRated == nil || *body.PrevTotalRated != 1 {
		t.Fatalf("prev_total_rated=%v, want 1 (December)", body.PrevTotalRated)
	}
	if body.VsPreviousTotalRated == nil || *body.VsPreviousTotalRated != 4 {
		t.Fatalf("vs_previous_total_rated=%v, want 4", body.VsPreviousTotalRated)
	}
	if body.IsReturnMonth {
		t.Fatal("january after december should not be a 60-day return")
	}
	if !body.IsRecordMonth {
		t.Fatal("expected january to be a record month")
	}
	if body.RatingContrast == nil || body.RatingContrast.ComparedCount < 3 {
		t.Fatalf("expected monthly contrast, got %+v", body.RatingContrast)
	}

	returnResp := h.GET(t, "/api/me/recap/2025/12", ownerTok)
	if returnResp.StatusCode != http.StatusOK {
		t.Fatalf("december recap: got %d, want 200", returnResp.StatusCode)
	}
	var decBody struct {
		IsReturnMonth           bool `json:"is_return_month"`
		DaysSincePreviousRating *int `json:"days_since_previous_rating"`
	}
	if err := json.NewDecoder(returnResp.Body).Decode(&decBody); err != nil {
		t.Fatal(err)
	}
	if !decBody.IsReturnMonth {
		t.Fatal("expected december return after october pause")
	}
	if decBody.DaysSincePreviousRating == nil || *decBody.DaysSincePreviousRating < 60 {
		t.Fatalf("days_since_previous_rating=%v, want >= 60", decBody.DaysSincePreviousRating)
	}
}
