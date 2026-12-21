package apiremoved

import (
	"net/http"
	"strings"
)

// GET reports routes removed per backend-go rewrite (watch parties, in-app playback).
func GET(path string) bool {
	if strings.HasPrefix(path, "/api/watch-parties") {
		return true
	}
	if strings.HasPrefix(path, "/api/films/") && strings.HasSuffix(path, "/playback") {
		return true
	}
	return false
}

// Handler responds 404 JSON like FastAPI.
func Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"detail":"not_found"}`))
}
