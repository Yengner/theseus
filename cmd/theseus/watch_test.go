package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

// When GitHub can't be reached, the dashboard has to say so instead of looking up to date.
func TestWatchSaysWhenGitHubIsDown(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got := make(chan api.Changes, 1)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c api.Changes
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
		got <- c
	}))
	defer hub.Close()

	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() {
		(&project{root: dir}).watchGitHub(ctx, api.NewClient(hub.URL, "k"), "gametime")
		close(ended)
	}()
	select {
	case c := <-got:
		if c.Problem == "" {
			t.Errorf("got %+v, want a problem", c)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("it never told the hub")
	}
	stop()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("it didn't stop")
	}
}
