//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPostAndPatchCardsPersistCustomTags(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99441)
	kpID := 770441
	filmID := support.SeedFilm(t, h.Pool, kpID, "Tag Persist Film", []string{"драма"}, 77441, "Dir")

	createBody := fmt.Sprintf(`{
  "film_id": %d,
  "rating": 8,
  "company": "alone",
  "mood_before": "relax",
  "mood_after": "enjoyed",
  "custom_tags": [" Wow ", "wow", "Noir"]
}`, filmID)
	resp := h.POSTJSONAuth(t, "/api/cards", createBody, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status %d", resp.StatusCode)
	}
	var created struct {
		ID         int      `json:"id"`
		CustomTags []string `json:"custom_tags"`
		FilmTitle  string   `json:"film_title"`
	}
	decodeJSON(t, resp.Body, &created)
	if created.ID <= 0 || created.FilmTitle == "" {
		t.Fatalf("incomplete create response %#v", created)
	}
	if len(created.CustomTags) != 2 {
		t.Fatalf("create custom_tags = %#v", created.CustomTags)
	}
	tagSet := map[string]struct{}{created.CustomTags[0]: {}, created.CustomTags[1]: {}}
	if _, ok := tagSet["Wow"]; !ok {
		t.Fatalf("missing Wow in %#v", created.CustomTags)
	}
	if _, ok := tagSet["Noir"]; !ok {
		t.Fatalf("missing Noir in %#v", created.CustomTags)
	}

	patchBody := `{"custom_tags":["neo","neo","sci-fi"]}`
	resp = h.PATCHJSONAuth(t, fmt.Sprintf("/api/cards/%d", created.ID), patchBody, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch status %d", resp.StatusCode)
	}
	var patched struct {
		CustomTags []string `json:"custom_tags"`
	}
	decodeJSON(t, resp.Body, &patched)
	if len(patched.CustomTags) != 2 {
		t.Fatalf("patched tags %#v", patched.CustomTags)
	}
}
