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