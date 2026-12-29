package hub

import (
	"crypto/subtle"
	"net/http"
)

// RequireKey lets anyone read, but only callers with the key can change something.
func RequireKey(secret string, next http.Handler) http.Handler {
	expected := []byte("Bearer " + secret)

	handleRequest := func(w http.ResponseWriter, r *http.Request) {
		// RequireKey allows public GET and HEAD requests and requires a valid bearer token for all other methods.
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			provided := []byte(r.Header.Get("Authorization"))
			if subtle.ConstantTimeCompare(provided, expected) != 1 {
				http.Error(w, "missing or wrong key", http.StatusUnauthorized)
				return 
			}		
		}
		next.ServeHTTP(w, r)
	}
	
	return http.HandlerFunc(handleRequest)
}