package hub

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Yengner/mini-apollo/internal/api"
	"github.com/Yengner/mini-apollo/internal/planner"
)

// saveReport remembers the agent's latest check-in.
func saveReport(tx *sql.Tx, service string, s planner.State) error {
	_, err := tx.Exec(`
		INSERT INTO reported (service, image, healthy, seen_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (service) DO UPDATE SET
			image = excluded.image, healthy = excluded.healthy, seen_at = excluded.seen_at`,
		service, s.Digest, s.Healthy, time.Now().Unix())
	return err
}

// Status describes a service and its last five plans, newest first.
func (h *Hub) Status(service string) (*api.ServiceStatus, error) {
	out := &api.ServiceStatus{Service: service, Plans: []api.PlanRecord{}}
	err := h.inTx(func(tx *sql.Tx) error {
		err := tx.QueryRow(`SELECT image FROM desired WHERE service = ?`, service).Scan(&out.Desired)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		var seen int64
		err = tx.QueryRow(`SELECT image, healthy, seen_at FROM reported WHERE service = ?`, service).
			Scan(&out.Running, &out.Healthy, &seen)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			t := time.Unix(seen, 0)
			out.LastSeen = &t
		}

		rows, err := tx.Query(`
			SELECT id, from_image, to_image, status, reason, unixepoch(created_at)
			FROM plans WHERE service = ? ORDER BY id DESC LIMIT 5`, service)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p api.PlanRecord
			var created int64
			if err := rows.Scan(&p.ID, &p.From, &p.To, &p.Status, &p.Reason, &created); err != nil {
				return err
			}
			p.CreatedAt = time.Unix(created, 0)
			out.Plans = append(out.Plans, p)
		}
		return rows.Err() // the loop also ends early on an error
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
