package http

import (
	"net/http"
	"strings"
)

const (
	headerOrigin           = "Origin"
	headerAllowOrigin      = "Access-Control-Allow-Origin"
	headerAllowCredentials = "Access-Control-Allow-Credentials"
	headerAllowMethods     = "Access-Control-Allow-Methods"
	headerAllowHeaders     = "Access-Control-Allow-Headers"
	headerMaxAge           = "Access-Control-Max-Age"
	headerRequestMethod    = "Access-Control-Request-Method"
	headerRequestHeaders   = "Access-Control-Request-Headers"
	headerVary             = "Vary"
)

// CORS returns middleware that mirrors Python FastAPI CORSMiddleware:
// allow listed origins, credentials, requested methods/headers.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		allowed[o] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimSpace(r.Header.Get(headerOrigin))
			_, ok := allowed[origin]
			if origin != "" && ok {
				w.Header().Set(headerAllowOrigin, origin)
				w.Header().Set(headerAllowCredentials, "true")
				w.Header().Add(headerVary, headerOrigin)
			}
			if r.Method == http.MethodOptions && origin != "" && ok {
				method := strings.TrimSpace(r.Header.Get(headerRequestMethod))
				if method == "" {
					method = "GET,POST,PUT,PATCH,DELETE,OPTIONS"
				}
				w.Header().Set(headerAllowMethods, method)
				reqHeaders := strings.TrimSpace(r.Header.Get(headerRequestHeaders))
				if reqHeaders == "" {
					reqHeaders = "Authorization,Content-Type,Accept,X-Request-ID,X-Timezone"
				}
				w.Header().Set(headerAllowHeaders, reqHeaders)
				w.Header().Set(headerMaxAge, "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
