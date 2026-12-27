//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func putJSONAuth(t *testing.T, h *support.Harness, path, body, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, h.Server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put %s: %v", path, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestPutTrailerReminder(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 88404)
	filmID := support.SeedFilm(t, h.Pool, 884041, "Remind Film", []string{"Drama"}, 1, "Dir")

	resp := putJSONAuth(t, h, "/api/me/trailer-reminders", fmt.Sprintf(`{"film_id":%d}`, filmID), tok)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("put reminder %d", resp.StatusCode)
	}
	var n int
	err := h.Pool.QueryRow(context.Background(), `
SELECT COUNT(*) FROM user_trailer_reminder WHERE user_id = $1 AND film_id = $2`, userID, filmID).Scan(&n)
	if err != nil || n != 1 {
		t.Fatalf("row count %d err %v", n, err)
	}
	resp = putJSONAuth(t, h, "/api/me/trailer-reminders", `{"film_id":99999999}`, tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing film %d", resp.StatusCode)
	}
}
