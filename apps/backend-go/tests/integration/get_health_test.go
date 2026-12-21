//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestHealthLiveness(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/health", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]string
	decodeJSON(t, resp.Body, &body)
	if body["status"] != "ok" {
		t.Fatalf("body %v", body)
	}
}

func TestHealthReadyOK(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/health/ready", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d body", resp.StatusCode)
	}
	var body struct {
		Status string `json:"status"`
		Checks map[string]struct {
			Status string `json:"status"`
		} `json:"checks"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.Status != "ok" {
		t.Fatalf("status field %q", body.Status)
	}
	if body.Checks["postgres"].Status != "ok" {
		t.Fatalf("postgres check %v", body.Checks)
	}
	if body.Checks["redis"].Status != "ok" {
		t.Fatalf("redis check %v", body.Checks)
	}
}
