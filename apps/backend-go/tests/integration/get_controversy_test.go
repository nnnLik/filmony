//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestWeeklyControversyRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/me/weekly-controversy", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestWeeklyControversyEmptyWithoutFollowing(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 940001)
	resp := h.GET(t, "/api/me/weekly-controversy", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		WeekStart   string  `json:"week_start"`
		Controversy *any    `json:"controversy"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.Controversy != nil {
		t.Fatalf("expected null controversy, got %v", body.Controversy)
	}
	if body.WeekStart == "" {
		t.Fatal("missing week_start")
	}
}