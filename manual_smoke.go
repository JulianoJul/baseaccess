package main

import (
	"net/http"
	"os"
)

const manualSmokeReadyPath = "/__manual-smoke-ready"

func withManualSmokeReadiness(next http.Handler) http.Handler {
	token := os.Getenv("MANUAL_SMOKE_TOKEN")
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == manualSmokeReadyPath {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(token))
			return
		}
		next.ServeHTTP(w, r)
	})
}
