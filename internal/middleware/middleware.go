// Package middleware provides HTTP middleware functions for the CRM API.
package middleware

import (
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware is a gorilla/mux-compatible middleware that logs each
// incoming request's method, URL, host, and timestamp in RFC3339 format.
// It wraps the next handler and passes through the ResponseWriter and Request
// unchanged so that the handler chain continues normally.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s | %s | %s | %s",
			r.Method,
			r.URL,
			r.Host,
			time.Now().Format(time.RFC3339),
		)
		next.ServeHTTP(w, r)
	})
}
