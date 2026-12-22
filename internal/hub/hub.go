package hub

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Yengner/mini-apollo/internal/agent"
	"github.com/Yengner/mini-apollo/internal/planner"
)

// Hub remembers what should run and hands plans to the agent.
// It keep everything in memeory, so a restart forgets it all.
type Hub struct {
	db *sql.DB
}

var ErrPlanNotOpen = errors.New("plan is not open")

// SetDesired records the image a service should run.
func (h *Hub) SetDesired(service, image string) error {
	_, err := h.db.Exec(
		`INSERT INTO desired (service, image) Values (?, ?)
		ON CONFLICT (service) DO UPDATE SET image = excluded.image`,
		service, image)

	return err
}

// Desired returns the image a service should run, or "" if none is set.
func (h *Hub) Desired(service string) (string, error) {
	var image string
	err := h.db.QueryRow(`SELECT image FROM desired WHERE service = ?`, service).Scan(&image)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return image, err
}

// Heartbeat takes the agent's report and returns a plan to run, or nil.
// The agent must not send one for a service while it is applying a plan to it.
func (h *Hub) Heartbeat(service string, reported planner.State) (*planner.Plan, error) {
	var send *planner.Plan
	err := h.inTx(func(tx *sql.Tx) error {
		var desired string
		err := tx.QueryRow(`SELECT image FROM desired WHERE service = ?`, service).Scan(&desired)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		open, err := openPlan(tx, service)
		if err != nil {
			return err
		}

		d := planner.Decide(desired, &reported, open)
		switch d.Action {
		case planner.CreatePlan:
			p := planner.Plan{From: d.From, To: d.To}
			send = &p
			return tx.QueryRow(`
				INSERT INTO plans (service, from_image, to_image) VALUES (?, ?, ?)
				RETURNING id`, service, p.From, p.To).Scan(&p.ID)

		case planner.Wait:
			// The agent only checks in when idle, so it lost this plan. Send it again.
			send = open

		case planner.CancelPlan:
			return closePlan(tx, open.ID, "cancelled", "desired version changed back")

		case planner.DoNothing:
			// The plan worked, but the agent crashed before telling us.
			if open != nil && open.To == reported.Digest {
				return closePlan(tx, open.ID, "succeeded", "found running at check-in")
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("heartbeat for %s: %w", service, err)
	}
	return send, nil
}

// Finish records how a plan ended.
func (h *Hub) Finish(service, planID string, status agent.Status, reason string) error {
	return h.inTx(func(tx *sql.Tx) error {
		// Only an open plan matches, so a repeated report changes nothing.
		var from, to string
		err := tx.QueryRow(`
			UPDATE plans SET status = ?, reason = ?
			WHERE id = ? AND service = ? AND status = 'open'
			RETURNING from_image, to_image`,
			statusText(status), reason, planID, service).Scan(&from, &to)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s for %s", ErrPlanNotOpen, planID, service)
		}
		if err != nil {
			return err
		}

		if status == agent.Succeeded {
			return nil
		}
		next := "" // failed: hands off until a person picks a version
		if status == agent.RolledBack {
			next = from // don't retry the broken version
		}
		// If someone asked for another version meanwhile, no row matches and theirs stays.
		_, err = tx.Exec(`UPDATE desired SET image = ? WHERE service = ? AND image = ?`, next, service, to)
		return err
	})
}

// openPlan returns the service's open plan, or nil.
func openPlan(tx *sql.Tx, service string) (*planner.Plan, error) {
	var p planner.Plan
	err := tx.QueryRow(`
		SELECT id, from_image, to_image FROM plans
		WHERE service = ? AND status = 'open'`, service).Scan(&p.ID, &p.From, &p.To)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func closePlan(tx *sql.Tx, id, status, reason string) error {
	_, err := tx.Exec(`UPDATE plans SET status = ?, reason = ? WHERE id = ?`, status, reason, id)
	return err
}

// statusText is how a status is written in the database.
func statusText(s agent.Status) string {
	switch s {
	case agent.Succeeded:
		return "succeeded"
	case agent.RolledBack:
		return "rolled_back"
	default:
		return "failed"
	}
}
