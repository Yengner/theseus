package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

func TestFreshState(t *testing.T) {
	pair := api.Versions{
		New: api.Version{Commit: "b", Port: 3001},
		Old: api.Version{Commit: "a", Port: 3002},
	}
	for _, tt := range []struct {
		name      string
		age       int
		running   api.Versions
		wantError bool
	}{
		{"recent", 10, pair, false},
		{"stale", 11, pair, true},
		{"missing versions", 0, api.Versions{}, true},
		{"incomplete pair", 0, api.Versions{New: pair.New}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(api.AppState{SecondsAgo: tt.age, Router: api.RouterReport{Running: tt.running}})
			}))
			defer hub.Close()
			client := api.NewClient(hub.URL, "")
			_, err := freshState(t.Context(), client, "shop")
			if (err != nil) != tt.wantError {
				t.Fatalf("freshState returned %v", err)
			}
		})
	}
}

func TestWaitForCancelsProbe(t *testing.T) {
	err := waitFor(t.Context(), 10*time.Millisecond, "timed out", func(ctx context.Context) bool {
		<-ctx.Done()
		return false
	})
	if err == nil || err.Error() != "timed out" {
		t.Fatalf("got %v", err)
	}
}
