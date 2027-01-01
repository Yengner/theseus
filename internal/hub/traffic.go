package hub

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/api"
)

// saveMinute keeps one minute of traffic for a day. The router sends each minute many times,
// so saving the same one again changes nothing.
func (h *Hub) saveMinute(service string, m api.Minute) error {
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return h.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO traffic (service, minute, body) VALUES (?, ?, ?)`,
			service, m.At.Unix(), body); err != nil {
			return err
		}
		_, err := tx.Exec(`DELETE FROM traffic WHERE minute < unixepoch('now') - 86400`)
		return err
	})
}

// Traffic returns the last hour, oldest first. A minute that isn't there means the router was off.
func (h *Hub) Traffic(service string) ([]api.Minute, error) {
	rows, err := h.db.Query(`
		SELECT body FROM traffic WHERE service = ? AND minute >= unixepoch('now') - 3660
		ORDER BY minute`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []api.Minute{}
	for rows.Next() {
		var body []byte
		var m api.Minute
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &m); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (h *Hub) handleTraffic(w http.ResponseWriter, r *http.Request) {
	list, err := h.Traffic(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(list); err != nil {
		log.Printf("write traffic: %v", err)
	}
}
