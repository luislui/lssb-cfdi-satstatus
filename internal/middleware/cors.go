package middleware

import (
	"net/http"
	"strings"
)

// originSet builds a set of allowed origins for quick lookup.
func originSet(origins []string) map[string]bool {
	set := make(map[string]bool)
	for _, o := range origins {
		set[strings.TrimSpace(o)] = true
	}
	return set
}

// CORS returns a middleware that sets CORS headers.
// If origins is empty, "*" is used. Otherwise the request's Origin is reflected if it is in the list.
func CORS(origins []string) func(http.Handler) http.Handler {
	allowed := originSet(origins)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if len(allowed) == 0 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else if origin != "" && allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
