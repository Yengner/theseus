package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/api"
)

// Versions returns the saved versions, or empty ones if nobody set them yet.
func (h *Hub) Versions(service string) (api.Versions, error) {
	var v api.Versions
	var body string
	err := h.db.QueryRow(`SELECT body FROM versions WHERE service = ?`, service).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	err = json.Unmarshal([]byte(body), &v)
	return v, err
}

// SetVersions saves both at once, so nobody can read half a change.
func (h *Hub) SetVersions(service string, v api.Versions) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = h.db.Exec(`
		INSERT INTO versions (service, body) VALUES (?, ?)
		ON CONFLICT (service) DO UPDATE SET body = excluded.body`, service, string(body))
	return err
}

func (h *Hub) handleVersions(w http.ResponseWriter, r *http.Request) {
	v, err := h.Versions(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write versions: %v", err)
	}
}

func (h *Hub) handleSetVersions(w http.ResponseWriter, r *http.Request) {
	var v api.Versions
	if !readJSON(w, r, &v) {
		return
	}
	if err := v.Check(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	service := r.PathValue("service")
	if err := h.SetVersions(service, v); err != nil {
		serverError(w, err)
		return
	}
	log.Printf("%s: new is %s on %d, old is %s on %d", service, v.New.Commit, v.New.Port, v.Old.Commit, v.Old.Port)
	w.WriteHeader(http.StatusNoContent)
}
