package main

import (
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/hub"
)

func TestRecorder(t *testing.T) {
	h, err := hub.Open(filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	srv := httptest.NewServer(h.Handler())
	defer srv.Close()

	settings := map[string]string{"DATABASE_URL": "postgres://fan:s3cr3tpw@db/gametime", "PORT": "3000"}
	r := newRecorder(api.NewClient(srv.URL, ""), io.Discard, "gametime", api.Run{Commit: "8a1baf1d02c3", Title: "Fix scoring", Unchecked: "GitHub is down"}, settings)
	r.step("Build", func(out io.Writer) error {
		fmt.Fprint(out, strings.Repeat("x", 3*keepOutput), " built on 3000")
		return nil
	})
	r.step("Start", func(out io.Writer) error {
		fmt.Fprintln(out, "using postgres://fan:s3cr3tpw@db/gametime")
		return errors.New("bad password s3cr3tpw")
	})
	r.finish(api.RunFailed)

	runs, err := h.Runs("gametime")
	if err != nil || len(runs) != 1 {
		t.Fatalf("got %d runs, %v", len(runs), err)
	}
	run, err := h.Run("gametime", runs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != api.RunFailed || run.Finished.IsZero() || len(run.Steps) != 2 {
		t.Fatalf("run = %+v", run)
	}
	if runs[0].Unchecked != "GitHub is down" || runs[0].Title != "Fix scoring" {
		t.Errorf("the list lost the title or the reason: %+v", runs[0])
	}
	build, start := run.Steps[0], run.Steps[1]
	if build.Status != api.RunPassed || !strings.HasSuffix(build.Output, "built on 3000") {
		t.Errorf("build: %s, ends with %q", build.Status, build.Output[len(build.Output)-20:])
	}
	if len(build.Output) > keepOutput+100 {
		t.Errorf("kept %d bytes, want about %d", len(build.Output), keepOutput)
	}
	if start.Status != api.RunFailed || !strings.Contains(start.Output, "bad password [hidden]") {
		t.Errorf("start: %s, %q", start.Status, start.Output)
	}
	if strings.Contains(start.Output, "s3cr3tpw") {
		t.Error("the password was saved")
	}
}

func TestShipSurvivesADeadHub(t *testing.T) {
	r := newRecorder(api.NewClient("http://127.0.0.1:1", ""), io.Discard, "gametime", api.Run{Commit: "8a1baf1d02c3"}, nil)
	if err := r.step("Build", func(io.Writer) error { return nil }); err != nil {
		t.Error("a hub problem broke the ship:", err)
	}
	r.finish(api.RunShipped)
}
