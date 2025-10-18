package util

import (
	"net/http"
)

func Authenticate(w http.ResponseWriter, r *http.Request) {
	api_key := r.Header.Get("X-API-Key")
	if api_key == "" {
		http.Error(w, "Missing API key", http.StatusUnauthorized)
		return
	}
}
