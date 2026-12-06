package router

import (
	"log"
	"net/http"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)

		log.Printf("\n\nMethod [%s] | Duration: %s\n• %v", r.Method, time.Since(start), r.URL.Path)
	})
}
