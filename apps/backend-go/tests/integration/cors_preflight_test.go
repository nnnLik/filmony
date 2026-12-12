//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestCORSPreflightBootstrap(t *testing.T) {
	h := support.New(t)
	req, err := http.NewRequest(http.MethodOptions, h.Server.URL+"/api/me/bootstrap", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://filmony.admin-garbata.lol")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://filmony.admin-garbata.lol" {
		t.Fatalf("allow origin %q", got)
	}
}
