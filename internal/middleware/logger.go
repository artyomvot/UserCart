package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Printf("[REQUEST] %s %s", r.Method, r.URL.Path)

		next(w, r)

		log.Printf("[RESPONSE] %s %s completed in %v", r.Method, r.URL.Path, time.Since(start))
	}
}
