//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPatchMeWatchlistEntryReturnsItem(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 97201)
	kpID := 770201
	filmID := support.SeedFilm(t, h.Pool, kpID, "Patch Watchlist Film", []string{"драма"}, 77201, "Dir")

	createResp := postMeWatchlistAuth(t, h, fmt.Sprintf(`{"film_id":%d,"company":"alone","watch_note":"old note"}`, filmID), tok)
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d", createResp.StatusCode)
	}
	var created struct {
		EntryID           int  `json:"entry_id"`
		PlannedUserCardID *int `json:"planned_user_card_id"`
	}
	decodeJSON(t, createResp.Body, &created)
	if created.PlannedUserCardID == nil {
		t.Fatal("missing planned_user_card_id")
	}

	patchResp := h.PATCHJSONAuth(t, fmt.Sprintf("/api/me/watchlist/%d", created.EntryID), `{
  "company": "partner",
  "watch_note": "new note",
  "watch_with_user_ids": []
}`, tok)
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch status %d body %s", patchResp.StatusCode, readBody(t, patchResp))
	}
	var patched struct {
		EntryID int `json:"entry_id"`
	}
	decodeJSON(t, patchResp.Body, &patched)
	if patched.EntryID != created.EntryID {
		t.Fatalf("entry_id %d want %d", patched.EntryID, created.EntryID)
	}
	var company, watchNote string
	if err := h.Pool.QueryRow(context.Background(), `
SELECT company, watch_note FROM user_card WHERE id = $1`, *created.PlannedUserCardID).Scan(&company, &watchNote); err != nil {
		t.Fatalf("load planned card: %v", err)
	}
	if company != "partner" || watchNote != "new note" {
		t.Fatalf("planned meta company=%q watch_note=%q", company, watchNote)
	}
}
