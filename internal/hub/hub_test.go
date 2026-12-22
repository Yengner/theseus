package hub

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/Yengner/mini-apollo/internal/agent"
	"github.com/Yengner/mini-apollo/internal/planner"
)

func openHub(t *testing.T, path string) *Hub {
	t.Helper()
	h, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// newHub returns a hub with its own empty database.
func newHub(t *testing.T) *Hub {
	t.Helper()
	return openHub(t, filepath.Join(t.TempDir(), "test.db"))
}

func want(t *testing.T, h *Hub, image string) {
	t.Helper()
	if err := h.SetDesired("web", image); err != nil {
		t.Fatal(err)
	}
}

// checkIn reports that image is running and returns the hub's plan.
func checkIn(t *testing.T, h *Hub, image string) *planner.Plan {
	t.Helper()
	p, err := h.Heartbeat("web", planner.State{Digest: image, Healthy: true})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func finish(t *testing.T, h *Hub, p *planner.Plan, s agent.Status) {
	t.Helper()
	if err := h.Finish("web", p.ID, s, "test"); err != nil {
		t.Fatal(err)
	}
}

// startPlan returns a hub that just handed out a plan from a to b.
func startPlan(t *testing.T) (*Hub, *planner.Plan) {
	t.Helper()
	h := newHub(t)
	want(t, h, "b")
	p := checkIn(t, h, "a")
	if p == nil || p.From != "a" || p.To != "b" {
		t.Fatalf("plan = %+v, want a to b", p)
	}
	return h, p
}

func TestNoPlanWhenNothingIsWanted(t *testing.T) {
	if p := checkIn(t, newHub(t), "a"); p != nil {
		t.Errorf("plan = %+v, want nil", p)
	}
}

func TestSuccessStopsTheLoop(t *testing.T) {
	h, p := startPlan(t)
	finish(t, h, p, agent.Succeeded)
	if again := checkIn(t, h, "b"); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestLostPlanIsSentAgain(t *testing.T) {
	h, p := startPlan(t)
	again := checkIn(t, h, "a")
	if again == nil || again.ID != p.ID {
		t.Errorf("plan = %+v, want %s again", again, p.ID)
	}
}

func TestRollbackIsNotRetried(t *testing.T) {
	h, p := startPlan(t)
	finish(t, h, p, agent.RolledBack)
	if got, err := h.Desired("web"); got != "a" || err != nil {
		t.Errorf("desired = %q, %v, want a", got, err)
	}
	if again := checkIn(t, h, "a"); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestFailedDeployKeepsTheOldVersion(t *testing.T) {
	h, p := startPlan(t)
	finish(t, h, p, agent.Failed) // for example, the image doesn't exist
	if got, err := h.Desired("web"); got != "a" || err != nil {
		t.Errorf("desired = %q, %v, want a", got, err)
	}
	if again := checkIn(t, h, "a"); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestDownServiceGetsOneMoreTry(t *testing.T) {
	h, p := startPlan(t)
	finish(t, h, p, agent.Failed)

	retry := checkIn(t, h, "") // nothing is running
	if retry == nil || retry.From != "" || retry.To != "a" {
		t.Fatalf("plan = %+v, want nothing to a", retry)
	}
	finish(t, h, retry, agent.Failed)
	if again := checkIn(t, h, ""); again != nil {
		t.Errorf("plan = %+v, want nil, a person has to step in", again)
	}
}

func TestNewerRequestSurvivesARollback(t *testing.T) {
	h, p := startPlan(t)
	want(t, h, "c")
	finish(t, h, p, agent.RolledBack)
	next := checkIn(t, h, "a")
	if next == nil || next.To != "c" {
		t.Errorf("plan = %+v, want a plan to c", next)
	}
}

func TestCrashAfterUpgradeClosesThePlan(t *testing.T) {
	h, p := startPlan(t)
	if again := checkIn(t, h, "b"); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
	if err := h.Finish("web", p.ID, agent.Succeeded, ""); !errors.Is(err, ErrPlanNotOpen) {
		t.Errorf("err = %v, want ErrPlanNotOpen", err)
	}
}

func TestRevertCancelsThePlan(t *testing.T) {
	h, p := startPlan(t)
	want(t, h, "a") // changed my mind
	if again := checkIn(t, h, "a"); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
	if err := h.Finish("web", p.ID, agent.Succeeded, ""); !errors.Is(err, ErrPlanNotOpen) {
		t.Errorf("err = %v, want ErrPlanNotOpen", err)
	}
}

func TestHubRemembersAfterARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	h := openHub(t, path)
	want(t, h, "b")
	first := checkIn(t, h, "a")
	h.Close()

	h = openHub(t, path) // same file, new hub
	again := checkIn(t, h, "a")
	if again == nil || again.ID != first.ID {
		t.Fatalf("plan = %+v, want %s again", again, first.ID)
	}
	finish(t, h, again, agent.Succeeded)

	want(t, h, "c")
	if next := checkIn(t, h, "b"); next == nil || next.ID == first.ID {
		t.Errorf("plan = %+v, want a new ID", next)
	}
}
