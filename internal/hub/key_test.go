package hub

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireKey(t *testing.T) {
	const secret = "a-test-key-that-is-long-enough"
	tests := []struct {
		name, method, header string
		allowed              bool
	}{
		{"anyone can read", "GET", "", true},
		{"change with the key", "PUT", "Bearer " + secret, true},
		{"change without a key", "PUT", "", false},
		{"change with a wrong key", "PUT", "Bearer nope", false},
		{"key without Bearer", "PUT", secret, false},
		{"POST needs it", "POST", "", false},
		{"DELETE needs it", "DELETE", "", false},
	}
	for _, tt := range tests {
		reached := false
		handler := RequireKey(secret, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			reached = true
		}))
		req := httptest.NewRequest(tt.method, "/", nil)
		if tt.header != "" {
			req.Header.Set("Authorization", tt.header)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if reached != tt.allowed {
			t.Errorf("%s: reached the hub = %v, want %v", tt.name, reached, tt.allowed)
		}
		if !tt.allowed && rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: code = %d, want 401", tt.name, rec.Code)
		}
	}
}
