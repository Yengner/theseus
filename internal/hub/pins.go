package hub

import "database/sql"

// Pin sends a feature to the old version.
func (h *Hub) Pin(service, feature, reason string) error {
	return h.changePin("pinned", service, feature, reason,
		`INSERT INTO pins (service, feature) VALUES (?, ?) ON CONFLICT DO NOTHING`)
}

// Unpin sends a feature back to the new version.
func (h *Hub) Unpin(service, feature, reason string) error {
	return h.changePin("unpinned", service, feature, reason,
		`DELETE FROM pins WHERE service = ? AND feature = ?`)
}

// changePin makes the change and records it, or does neither.
func (h *Hub) changePin(action, service, feature, reason, change string) error {
	return h.inTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(change, service, feature)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n == 0 {
			return err // n == 0: it was already that way, so nothing to record
		}
		_, err = tx.Exec(`
			INSERT INTO pin_events (service, feature, action, reason) VALUES (?, ?, ?, ?)`,
			service, feature, action, reason)
		return err
	})
}

// Pins lists the features that go to the old version.
func (h *Hub) Pins(service string) ([]string, error) {
	rows, err := h.db.Query(`SELECT feature FROM pins WHERE service = ? ORDER BY feature`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	features := []string{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, err
		}
		features = append(features, f)
	}
	return features, rows.Err()
}
