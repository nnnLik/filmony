package apijson

import (
	"encoding/json"
	"net/http"
)

// Write encodes v as JSON with the given status.
func Write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// DetailError matches FastAPI HTTPException body shape.
func DetailError(w http.ResponseWriter, code int, detail string) {
	Write(w, code, map[string]string{"detail": detail})
}

// DetailObject matches FastAPI HTTPException body with structured detail.
func DetailObject(w http.ResponseWriter, code int, detail any) {
	Write(w, code, map[string]any{"detail": detail})
}
