//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestStreakZeroForNewUser(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 930010)
	resp := h.GET(t, "/api/me/streak", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]int
	decodeJSON(t, resp.Body, &body)
	if body["current"] != 0 {
		t.Fatalf("current %d", body["current"])
	}
}
