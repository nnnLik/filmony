//go:build integration

package integration_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMeProfileResponseHasNoBioKey(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99301)

	resp := h.GET(t, "/api/me/profile", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("profile status %d", resp.StatusCode)
	}
	var raw map[string]json.RawMessage
	decodeJSON(t, resp.Body, &raw)
	if _, ok := raw["bio"]; ok {
		t.Fatal("response must not include bio key")
	}
}

func TestPatchMeProfileIgnoresLegacyBioField(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99302)

	resp := h.PATCHJSONAuth(t, "/api/me/profile", `{"bio":"legacy bio should be ignored","display_name":"Patched Name"}`, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch status %d body %s", resp.StatusCode, readBody(t, resp))
	}

	resp = h.GET(t, "/api/me/profile", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("profile after patch %d", resp.StatusCode)
	}
	var profile struct {
		DisplayName *string `json:"display_name"`
	}
	decodeJSON(t, resp.Body, &profile)
	if profile.DisplayName == nil || *profile.DisplayName != "Patched Name" {
		t.Fatalf("display_name %+v", profile.DisplayName)
	}
}
