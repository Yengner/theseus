package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/api"
)

// SaveChanges replaces what we know about an app's pull requests.
func (h *Hub) SaveChanges(service string, c api.Changes) error {
	body, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = h.db.Exec(`
		INSERT INTO changes (service, body, updated_at) VALUES (?, ?, unixepoch('now'))
		ON CONFLICT (service) DO UPDATE SET body = excluded.body, updated_at = excluded.updated_at`,
		service, body)
	return err
}

// Changes returns an app's pull requests, or sql.ErrNoRows if nobody has asked GitHub yet.
func (h *Hub) Changes(service string) (api.Changes, error) {
	var c api.Changes
	var body []byte
	var age int
	err := h.db.QueryRow(`
		SELECT body, unixepoch('now') - updated_at FROM changes WHERE service = ?`, service).Scan(&body, &age)
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(body, &c)
	c.SecondsAgo = age
	return c, err
}

func (h *Hub) handleChanges(w http.ResponseWriter, r *http.Request) {
	c, err := h.Changes(r.PathValue("service"))
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "nobody has asked GitHub about this app yet", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(c); err != nil {
		log.Printf("write changes: %v", err)
	}
}

func (h *Hub) handleSaveChanges(w http.ResponseWriter, r *http.Request) {
	var in api.Changes
	if !readJSON(w, r, &in) {
		return
	}
	if err := h.SaveChanges(r.PathValue("service"), in); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
