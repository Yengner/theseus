package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/api"
)

// canaryLife is how long a canary lasts, in seconds, unless ship renews it.
// If ship dies, everyone goes back to the proven version by themselves.
const canaryLife = 15

var errOtherCanary = errors.New("another release is in canary right now")

// Canary returns the canary, or an empty one if there's none or ship went quiet.
func (h *Hub) Canary(service string) (api.Canary, error) {
	return readCanary(h.db.QueryRow(selectCanary, service, canaryLife))
}

const selectCanary = `SELECT body FROM canaries WHERE service = ? AND unixepoch('now') - renewed_at <= ?`

func readCanary(row *sql.Row) (api.Canary, error) {
	var c api.Canary
	var body []byte
	err := row.Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(body, &c)
}

// KeepCanary saves the canary and restarts its clock. Only one release can be in canary.
func (h *Hub) KeepCanary(service string, c api.Canary) error {
	body, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return h.inTx(func(tx *sql.Tx) error {
		now, err := readCanary(tx.QueryRow(selectCanary, service, canaryLife))
		if err != nil {
			return err
		}
		if now != (api.Canary{}) && now.Version != c.Version {
			return errOtherCanary
		}
		_, err = tx.Exec(`
			INSERT INTO canaries (service, body, renewed_at) VALUES (?, ?, unixepoch('now'))
			ON CONFLICT (service) DO UPDATE SET body = excluded.body, renewed_at = excluded.renewed_at`,
			service, body)
		return err
	})
}

// EndCanary sends everyone back.
func (h *Hub) EndCanary(service string) error {
	_, err := h.db.Exec(`DELETE FROM canaries WHERE service = ?`, service)
	return err
}

func (h *Hub) handleCanary(w http.ResponseWriter, r *http.Request) {
	c, err := h.Canary(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(c); err != nil {
		log.Printf("write canary: %v", err)
	}
}

func (h *Hub) handleKeepCanary(w http.ResponseWriter, r *http.Request) {
	var c api.Canary
	if !readJSON(w, r, &c) {
		return
	}
	if err := c.Check(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.KeepCanary(r.PathValue("service"), c)
	if errors.Is(err, errOtherCanary) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) handleEndCanary(w http.ResponseWriter, r *http.Request) {
	if err := h.EndCanary(r.PathValue("service")); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
