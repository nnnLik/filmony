//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestNonDeveloperGetDeveloperModeIsFalse(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 77001)
	resp := h.GET(t, "/api/me/developer-mode", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]bool
	decodeJSON(t, resp.Body, &body)
	if body["is_developer"] || body["enabled"] {
		t.Fatalf("body %v", body)
	}
}

func TestFeatureFlagsGlobalDefaultsForRegularUser(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 77002)
	resp := h.GET(t, "/api/me/feature-flags", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		DeveloperMode bool            `json:"developer_mode"`
		Flags         map[string]bool `json:"flags"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.DeveloperMode {
		t.Fatal("developer_mode")
	}
	if body.Flags["year_recap_enabled"] {
		t.Fatal("year_recap_enabled")
	}
}
