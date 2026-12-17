// Package httpapi wires HTTP routes to handlers using the standard library
// net/http mux (Go 1.22+ pattern matching, no external router needed yet).
package httpapi

import "net/http"

func withCORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, PATCH, PUT, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func NewRouter(allowedOrigin string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", handleHealth)

	return withCORS(allowedOrigin)(mux)
}
