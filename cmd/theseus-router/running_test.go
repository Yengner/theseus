package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
)

func TestVersionsMoveAndSurviveARestart(t *testing.T) {
	a := fakeApp(t, map[string]string{"/login": "a"})
	b := fakeApp(t, map[string]string{"/login": "b"})
	c := fakeApp(t, map[string]string{"/login": "c"})

	var saved atomic.Pointer[api.Versions]
	saved.Store(&api.Versions{New: api.Version{Commit: "b", Port: b}, Old: api.Version{Commit: "a", Port: a}})
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(saved.Load())
	}))
	ctx, client := context.Background(), api.NewClient(hub.URL, "")
	file := filepath.Join(t.TempDir(), "versions.json")

	moves := 0
	start := func() *running {
		r := &running{newApp: newVersion("new"), oldApp: newVersion("old"), hc: health.New(nil), file: file, moved: func() { moves++ }}
		r.start(ctx, client, "deepvisor")
		return r
	}
	answers := func(v *version) string {
		w := httptest.NewRecorder()
		v.handler.ServeHTTP(w, httptest.NewRequest("GET", "/login", nil))
		return w.Body.String()
	}

	r := start()
	if answers(r.newApp) != "b" || answers(r.oldApp) != "a" {
		t.Fatal("the router started on the wrong copies")
	}

	saved.Store(&api.Versions{New: api.Version{Commit: "c", Port: c}, Old: api.Version{Commit: "b", Port: b}})
	for range 2 { // the second time, nothing is different
		if err := r.refresh(ctx, client, "deepvisor"); err != nil {
			t.Fatal(err)
		}
	}
	if answers(r.newApp) != "c" || answers(r.oldApp) != "b" {
		t.Error("the router didn't move")
	}
	if moves != 2 {
		t.Errorf("moved %d times, want 2: the start and one change", moves)
	}

	hub.Close() // the hub crashes, then the router restarts
	if r := start(); answers(r.newApp) != "c" || answers(r.oldApp) != "b" {
		t.Error("lost the versions after a restart")
	}
}
