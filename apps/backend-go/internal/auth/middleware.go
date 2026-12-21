package auth

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const bearerPrefix = "Bearer "

// MiddlewareConfig drives optional or required session auth.
type MiddlewareConfig struct {
	JWTSecret            string
	SessionCookieName    string
	SessionMaxAgeSeconds int64
}

// TokenFromRequest reads bearer token or session cookie value.
func (c MiddlewareConfig) TokenFromRequest(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, bearerPrefix) {
		t := strings.TrimSpace(strings.TrimPrefix(auth, bearerPrefix))
		if t != "" {
			return t
		}
	}
	if c.SessionCookieName != "" {
		if cookie, err := r.Cookie(c.SessionCookieName); err == nil {
			t := strings.TrimSpace(cookie.Value)
			if t != "" {
				return t
			}
		}
	}
	return ""
}

// RequireUser rejects the request when session JWT is missing or invalid.
func RequireUser(cfg MiddlewareConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := cfg.TokenFromRequest(r)
			if token == "" {
				writeAuthError(w, http.StatusUnauthorized, "not authenticated")
				return
			}
			id, err := DecodeSessionJWT(cfg.JWTSecret, token)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, "invalid session")
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), id)))
		})
	}
}

// OptionalUser attaches user id to context when a valid session is present.
func OptionalUser(cfg MiddlewareConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := cfg.TokenFromRequest(r)
			if token != "" {
				if id, err := DecodeSessionJWT(cfg.JWTSecret, token); err == nil {
					r = r.WithContext(WithUserID(r.Context(), id))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserID is a helper for handlers (panics-free).
func UserID(r *http.Request) (uuid.UUID, bool) {
	return UserIDFromContext(r.Context())
}

func writeAuthError(w http.ResponseWriter, code int, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(`{"detail":"` + detail + `"}`))
}
