//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPatchProfileShowcase(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 88407)
	genres := []string{"Drama"}
	f1 := support.SeedRatedFilm(t, h.Pool, userID, 884071, "Show A", genres, 1, "Dir")
	f2 := support.SeedFilm(t, h.Pool, 884072, "Show B", genres, 1, "Dir")
	f3 := support.SeedFilm(t, h.Pool, 884073, "Show C", genres, 1, "Dir")
	support.SeedUserCardRating(t, h.Pool, userID, f2, 884072, 8)
	support.SeedUserCardRating(t, h.Pool, userID, f3, 884073, 9)

	resp := h.PATCHJSONAuth(t, "/api/me/profile", fmt.Sprintf(`{"showcase_film_ids":[%d,%d,%d]}`, f1, f2, f3), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch showcase %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/me/profile", tok)
	var prof map[string]any
	decodeJSON(t, resp.Body, &prof)
	ids, ok := prof["showcase_film_ids"].([]any)
	if !ok || len(ids) != 3 {
		t.Fatalf("showcase_film_ids %+v", prof["showcase_film_ids"])
	}

	resp = h.PATCHJSONAuth(t, "/api/me/profile", `{"showcase_film_ids":[1,2]}`, tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid count %d", resp.StatusCode)
	}

	resp = h.PATCHJSONAuth(t, "/api/me/profile", `{"showcase_film_ids":[]}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("clear showcase %d", resp.StatusCode)
	}
}
