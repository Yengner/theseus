package hub

import (
	"errors"
	"fmt"
	"github.com/Yengner/mini-apollo/internal/agent"
	"github.com/Yengner/mini-apollo/internal/planner"
	"sync"
)

// Hub remembers what should run and hands plans to the agent.
// It keep everything in memeory, so a restart forgets it all.
type Hub struct {
	mu      sync.Mutex
	desired map[string]string
	open    map[string]*planner.Plan
	nextID  int
}

// New returns an empty Hub.
func New() *Hub {
	return &Hub{
		desired: make(map[string]string),
		open:    make(map[string]*planner.Plan),
	}
}

// SetDesired records the image a service should run.
func (h *Hub) SetDesired(service, image string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.desired[service] = image
}

// Desired returns the image a service should run, or "" if none is set.
func (h *Hub) Desired(service string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.desired[service]
}

// Heartbeat takes the agent's report and returns a plan to run, or nil.
// The agent must not send one for a service while it is applying a plan to it.
func (h *Hub) Heartbeat(service string, reported planner.State) *planner.Plan {
	h.mu.Lock()
	defer h.mu.Unlock()

	open := h.open[service]
	d := planner.Decide(h.desired[service], &reported, open)

	switch d.Action {
	case planner.CreatePlan:
		h.nextID++
		p := planner.Plan{ID: fmt.Sprintf("p%d", h.nextID), From: d.From, To: d.To}
		h.open[service] = &p
		return copyPlan(&p)

	case planner.Wait:
		// The agent only check in when idle, so it lost this plan. Send it again.
		return copyPlan(open)

	case planner.CancelPlan:
		delete(h.open, service)

	case planner.DoNothing:
		// The plan worked, but the agent crashed before telling us
		if open != nil && open.To == reported.Digest {
			delete(h.open, service)
		}
	}
	return nil

}

var ErrPlanNotOpen = errors.New("plan is not open")

// Finish records how a plan ended.
func (h *Hub) Finish(service, planID string, status agent.Status) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	p := h.open[service]
	if p == nil || p.ID != planID {
		return fmt.Errorf("%w: %s for %s", ErrPlanNotOpen, planID, service)
	}
	delete(h.open, service)

	// Someone asked for a different version while the plan ran. Keep theirs.
	if h.desired[service] != p.To {
		return nil
	}

	switch status {
	case agent.Succeeded:
		// Desired is already correct.
	case agent.RolledBack:
		h.desired[service] = p.From // don't retry the broken version
	default:
		h.desired[service] = "" // hands off until a person picks a version
	}
	return nil
}

// copyPLan keeps caller from changing the hub's own plan
func copyPlan(p *planner.Plan) *planner.Plan {
	if p == nil {
		return nil
	}
	c := *p
	return &c
}
