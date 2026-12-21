package sse

import "net/http"

// FlushResponse attempts to flush buffered response bytes (SSE).
func FlushResponse(w http.ResponseWriter) bool {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
		return true
	}
	for {
		u, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		w = u.Unwrap()
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
			return true
		}
	}
	if err := http.NewResponseController(w).Flush(); err == nil {
		return true
	}
	return false
}
