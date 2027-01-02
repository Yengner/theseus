package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/hub"
)

func TestHoldSurvivesRestartUntilHubConfirms(t *testing.T) {
	file := filepath.Join(t.TempDir(), "holds.json")
	offline := func(string, string) error { return errors.New("hub offline") }
	router := newRescuer(offline)
	router.file = file
	if err := router.load(); err != nil {
		t.Fatal(err)
	}

	router.start("login", "still trying")
	router.start("reports", "5 of 26 visits failed")
	compare(router, "reports", http.StatusInternalServerError, http.StatusOK)

	// Restart before even the first attempt to contact the hub.
	restarted := newRescuer(offline)
	restarted.file = file
	if err := restarted.load(); err != nil {
		t.Fatal(err)
	}
	if !restarted.wantsOld("reports", http.MethodPost) || restarted.switching("login") {
		t.Fatal("only the completed switch should survive")
	}
	restarted.tick(time.Now())

	var saved string
	recovered := newRescuer(func(feature, reason string) error {
		saved = feature + ": " + reason
		return nil
	})
	recovered.file = file
	if err := recovered.load(); err != nil {
		t.Fatal(err)
	}
	recovered.tick(time.Now())
	if saved != "reports: auto: 5 of 26 visits failed" {
		t.Fatalf("hub received %q", saved)
	}
	if recovered.switching("reports") {
		t.Fatal("the hub's pin should take over")
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "{}" {
		t.Fatalf("saved holds = %q, error = %v", data, err)
	}
}

func TestHoldsRejectDamagedFile(t *testing.T) {
	router := newRescuer(nil)
	router.file = filepath.Join(t.TempDir(), "holds.json")
	for _, data := range []string{`{"reports":`, `null`, `[]`} {
		if err := os.WriteFile(router.file, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if router.load() == nil {
			t.Errorf("accepted %q", data)
		}
	}
}

func TestHoldStillWorksWhenSaveFails(t *testing.T) {
	router := newRescuer(nil)
	dir := t.TempDir()
	router.file = filepath.Join(dir, "blocked", "holds.json")
	if err := os.WriteFile(filepath.Dir(router.file), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	router.start("reports", "too many errors")
	compare(router, "reports", http.StatusInternalServerError, http.StatusOK)
	if !router.wantsOld("reports", http.MethodPost) {
		t.Fatal("a failed write should leave reports on old")
	}
}

func TestRestoredHoldBecomesHubPin(t *testing.T) {
	dir := t.TempDir()
	db, err := hub.Open(filepath.Join(dir, "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(db.Handler())
	defer server.Close()
	client := api.NewClient(server.URL, "")
	pins := &pinList{file: filepath.Join(dir, "pins.json")}
	router := newRescuer(func(feature, reason string) error {
		return pins.pin(t.Context(), client, "shop", feature, reason)
	})
	router.file = filepath.Join(dir, "holds.json")
	if err := saveJSON(router.file, map[string]string{"reports": "5 of 26 visits failed"}); err != nil {
		t.Fatal(err)
	}
	if err := router.load(); err != nil {
		t.Fatal(err)
	}

	// The hub won't accept the pin until it knows the feature.
	router.tick(time.Now())
	if !router.wantsOld("reports", http.MethodPost) {
		t.Fatal("lost the hold after a rejected pin")
	}

	report := api.RouterReport{Features: []api.FeatureReport{{Name: "reports"}}}
	if err := client.SendRouterReport(t.Context(), "shop", report); err != nil {
		t.Fatal(err)
	}
	router.tick(time.Now())
	if router.switching("reports") || !pins.has("reports") {
		t.Fatal("the refreshed pin list should now keep reports on old")
	}
}
