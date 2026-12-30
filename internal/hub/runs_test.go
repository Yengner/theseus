package hub

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

func TestRuns(t *testing.T) {
	h := newHub(t)
	hourAgo := time.Now().Add(-time.Hour)
	save := func(id, status string) {
		t.Helper()
		run := api.Run{ID: id, Status: status, Started: hourAgo, Finished: hourAgo,
			Steps: []api.Step{{Name: "Build", Output: "lots of text"}}}
		if err := h.SaveRun("gametime", run); err != nil {
			t.Fatal(err)
		}
	}
	save("1", api.RunRunning)
	save("1", api.RunShipped) // the same run again, so it's replaced
	save("2", api.RunBlocked)
	save("3", api.RunRunning)
	if err := h.Pin("gametime", "scoring", "12 of 20 visits failed"); err != nil {
		t.Fatal(err)
	}

	runs, err := h.Runs("gametime")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 3 || runs[0].ID != "3" || runs[2].Status != api.RunShipped {
		t.Fatalf("runs = %+v, want 3 with the newest first", runs)
	}
	if runs[0].Steps[0].Output != "" {
		t.Error("the list should leave the output out")
	}
	if len(runs[2].Switched) != 1 || runs[2].Switched[0].Feature != "scoring" {
		t.Errorf("switched = %+v, want scoring on the shipped run", runs[2].Switched)
	}
	if len(runs[1].Switched) != 0 {
		t.Error("a blocked run never had visitors, so nothing can switch")
	}

	one, err := h.Run("gametime", "3")
	if err != nil || one.Steps[0].Output != "lots of text" || one.Status != api.RunRunning {
		t.Errorf("run = %+v, %v", one, err)
	}
	// Its program dies, so the saves stop.
	if _, err := h.db.Exec(`UPDATE runs SET updated_at = updated_at - 60`); err != nil {
		t.Fatal(err)
	}
	if one, _ = h.Run("gametime", "3"); one.Status != api.RunStopped {
		t.Errorf("a quiet run is %q, want stopped", one.Status)
	}
}

func TestRunsPages(t *testing.T) {
	h := newHub(t)
	for path, want := range map[string]string{
		"/apps/gametime/runs":            "<title>Theseus runs",
		"/style.css":                     "#planks",
		"/v1/services/gametime/runs":     "[]",
		"/v1/services/gametime/runs/abc": "no such run",
	} {
		rec := httptest.NewRecorder()
		h.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: no %q in %.80q", path, want, rec.Body.String())
		}
	}
}
