package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Yengner/mini-apollo/internal/api"
)

func TestPinsSurviveAHubCrash(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"paths":["/reports"]}`)
	}))
	client := api.NewClient(hub.URL)
	file := filepath.Join(t.TempDir(), "pins.json")

	pins := &pinList{file: file}
	if err := pins.refresh(context.Background(), client, "deepvisor"); err != nil {
		t.Fatal(err)
	}

	hub.Close() // the hub crashes
	if err := pins.refresh(context.Background(), client, "deepvisor"); err == nil {
		t.Fatal("want an error while the hub is down")
	}
	if !pins.usesOld("/reports") {
		t.Error("lost the pin when the hub went down")
	}

	restarted := &pinList{file: file} // then the router restarts too
	if err := restarted.load(); err != nil {
		t.Fatal(err)
	}
	if !restarted.usesOld("/reports") {
		t.Error("lost the pin after a restart")
	}
}
