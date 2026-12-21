//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestProfileCardsMergeYearRecapLibraryItem(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 98201)
	_, viewerTok := h.InsertUser(t, 98202)
	support.SeedRatedCards(t, h.Pool, ownerID, 10, 98201000)
	support.SeedYearRecapSnapshot(t, h.Pool, ownerID, 2026, false)

	resp := h.GET(t, fmt.Sprintf("/api/users/%s/cards", ownerID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cards status %d", resp.StatusCode)
	}
	var page struct {
		Items []struct {
			YearRecapYear *int `json:"year_recap_year"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &page)
	found := false
	for _, item := range page.Items {
		if item.YearRecapYear != nil && *item.YearRecapYear == 2026 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected virtual year recap card in profile grid, got %+v", page.Items)
	}

	resp = h.GET(t, fmt.Sprintf("/api/users/%s/cards?year_recaps_only=true", ownerID), ownerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("year_recaps_only status %d", resp.StatusCode)
	}
	decodeJSON(t, resp.Body, &page)
	if len(page.Items) != 1 || page.Items[0].YearRecapYear == nil || *page.Items[0].YearRecapYear != 2026 {
		t.Fatalf("year_recaps_only want single recap, got %+v", page.Items)
	}
}
