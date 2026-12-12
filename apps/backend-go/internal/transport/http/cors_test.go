package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSPreflightAllowedOrigin(t *testing.T) {
	h := CORS([]string{"https://filmony.admin-garbata.lol"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodOptions, "/api/me/bootstrap", nil)
	req.Header.Set("Origin", "https://filmony.admin-garbata.lol")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://filmony.admin-garbata.lol" {
		t.Fatalf("allow origin %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("credentials missing")
	}
	if rec.Header().Get("Access-Control-Allow-Methods") != "GET" {
		t.Fatalf("methods %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}
}

func TestCORSRejectsUnknownOrigin(t *testing.T) {
	innerHit := false
	h := CORS([]string{"https://filmony.admin-garbata.lol"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		innerHit = true
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodOptions, "/api/hello", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected allow origin")
	}
	if !innerHit || rec.Code != http.StatusOK {
		t.Fatalf("expected inner handler, got hit=%v status=%d", innerHit, rec.Code)
	}
}

func TestCORSGetEchoesOrigin(t *testing.T) {
	h := CORS([]string{"https://filmony.admin-garbata.lol"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "https://filmony.admin-garbata.lol")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://filmony.admin-garbata.lol" {
		t.Fatalf("allow origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
