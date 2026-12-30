package hub

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

const (
	keepRuns = 200 // per app, so the database doesn't grow forever
	quiet    = 30  // seconds; a ship saves every 5, so after this its program is gone
)

//go:embed runs.html
var runsPage []byte

//go:embed style.css
var style []byte

// shownRun is a run plus what happened to it later.
type shownRun struct {
	api.Run
	Switched []Event `json:"switched"` // features that went back to old while this was new
}

// SaveRun saves a run, replacing what it said before.
func (h *Hub) SaveRun(service string, run api.Run) error {
	body, err := json.Marshal(run)
	if err != nil {
		return err
	}
	return h.inTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			INSERT INTO runs (service, id, body, updated_at) VALUES (?, ?, ?, unixepoch('now'))
			ON CONFLICT (service, id) DO UPDATE SET body = excluded.body, updated_at = excluded.updated_at`,
			service, run.ID, body)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`
			DELETE FROM runs WHERE service = ? AND id NOT IN (
				SELECT id FROM runs WHERE service = ? ORDER BY id DESC LIMIT ?)`, service, service, keepRuns)
		return err
	})
}

// readRun turns one row into a run. The row is its body and seconds since it was saved.
func readRun(scan func(...any) error) (api.Run, error) {
	var run api.Run
	var body []byte
	var age int
	if err := scan(&body, &age); err != nil {
		return run, err
	}
	if err := json.Unmarshal(body, &run); err != nil {
		return run, err
	}
	if run.Status == api.RunRunning && age > quiet {
		run.Status = api.RunStopped
	}
	return run, nil
}

// Run returns one run with all its output, or sql.ErrNoRows.
func (h *Hub) Run(service, id string) (api.Run, error) {
	return readRun(h.db.QueryRow(`
		SELECT body, unixepoch('now') - updated_at FROM runs WHERE service = ? AND id = ?`,
		service, id).Scan)
}

// Runs returns the newest runs first, without their output.
func (h *Hub) Runs(service string) ([]shownRun, error) {
	rows, err := h.db.Query(`
		SELECT body, unixepoch('now') - updated_at FROM runs
		WHERE service = ? ORDER BY id DESC LIMIT 50`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []shownRun{}
	for rows.Next() {
		run, err := readRun(rows.Scan)
		if err != nil {
			return nil, err
		}
		for i := range run.Steps {
			run.Steps[i].Output = ""
		}
		runs = append(runs, shownRun{Run: run})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	until := time.Now().Add(time.Minute) // when the next version replaced this one
	for i := range runs {
		if runs[i].Status != api.RunShipped {
			continue
		}
		runs[i].Switched, err = h.switched(service, liveAt(runs[i].Run), until)
		if err != nil {
			return nil, err
		}
		until = liveAt(runs[i].Run)
	}
	return runs, nil
}

// liveAt is when visitors moved to the new copy. The run itself ends a little later.
func liveAt(run api.Run) time.Time {
	for _, s := range run.Steps {
		if s.Name == "Switch visitors" {
			return s.Finished
		}
	}
	return run.Finished
}

// switched lists the features that went to old between two times.
func (h *Hub) switched(service string, from, until time.Time) ([]Event, error) {
	rows, err := h.db.Query(`
		SELECT feature, action, reason, created_at FROM pin_events
		WHERE service = ? AND action = 'pinned' AND created_at >= ? AND created_at < ? ORDER BY id`,
		service, from.UTC().Format(time.DateTime), until.UTC().Format(time.DateTime))
	if err != nil {
		return nil, err
	}
	return readEvents(rows)
}

func (h *Hub) handleSaveRun(w http.ResponseWriter, r *http.Request) {
	var run api.Run
	if !readJSON(w, r, &run) {
		return
	}
	run.ID = r.PathValue("id")
	if err := h.SaveRun(r.PathValue("service"), run); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) handleRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := h.Runs(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(runs); err != nil {
		log.Printf("write runs: %v", err)
	}
}

// handleRun sends one run with all its output.
func (h *Hub) handleRun(w http.ResponseWriter, r *http.Request) {
	run, err := h.Run(r.PathValue("service"), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "no such run", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(run); err != nil {
		log.Printf("write run: %v", err)
	}
}

func handleRunsPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(runsPage)
}

func handleStyle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Write(style)
}
