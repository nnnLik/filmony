//go:build integration

package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestRoot(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]string
	decodeJSON(t, resp.Body, &body)
	if body["message"] != "Hello, World!" {
		t.Fatalf("body %v", body)
	}
}

func TestAPIHello(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/hello", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]string
	decodeJSON(t, resp.Body, &body)
	if body["message"] != "Hello from Filmony backend" {
		t.Fatalf("body %v", body)
	}
}

func decodeJSON(t *testing.T, r io.Reader, v any) {
	t.Helper()
	if err := json.NewDecoder(r).Decode(v); err != nil {
		t.Fatalf("json: %v", err)
	}
}
