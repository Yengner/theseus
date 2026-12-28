package hub

import "database/sql"

// Pin sends a path to the old version.
func (h *Hub) Pin(service, path, reason string) error {
	return h.changePin("pinned", service, path, reason,
		`INSERT INTO pins (service, path) VALUES (?, ?) ON CONFLICT DO NOTHING`)
}

// Unpin sends a path back to the new version.
func (h *Hub) Unpin(service, path, reason string) error {
	return h.changePin("unpinned", service, path, reason,
		`DELETE FROM pins WHERE service = ? AND path = ?`)
}

// changePin makes the change and records it, or does neither.
func (h *Hub) changePin(action, service, path, reason, change string) error {
	return h.inTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(change, service, path)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n == 0 {
			return err // n == 0: it was already that way, so nothing to record
		}
		_, err = tx.Exec(`
			INSERT INTO pin_events (service, path, action, reason) VALUES (?, ?, ?, ?)`,
			service, path, action, reason)
		return err
	})
}

// Pins lists the paths that go to the old version.
func (h *Hub) Pins(service string) ([]string, error) {
	rows, err := h.db.Query(`SELECT path FROM pins WHERE service = ? ORDER BY path`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	paths := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}
