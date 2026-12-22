package hub

import (
	"testing"

	"github.com/Yengner/mini-apollo/internal/agent"
	"github.com/Yengner/mini-apollo/internal/planner"
)

func running(image string) planner.State {
	return planner.State{Digest: image, Healthy: true}
}

// startPlan returns a hub that just handed out a plan from a to b.
func startPlan(t *testing.T) (*Hub, *planner.Plan) {
	t.Helper()
	h := New()
	h.SetDesired("web", "b")
	p := h.Heartbeat("web", running("a"))
	if p == nil || p.From != "a" || p.To != "b" {
		t.Fatalf("plan = %+v, want a to b", p)
	}
	return h, p
}

func TestNoPlanWhenNothingIsWanted(t *testing.T) {
	if p := New().Heartbeat("web", running("a")); p != nil {
		t.Errorf("plan = %+v, want nil", p)
	}
}

func TestSuccessStopsTheLoop(t *testing.T) {
	h, p := startPlan(t)
	if err := h.Finish("web", p.ID, agent.Succeeded); err != nil {
		t.Fatal(err)
	}
	if again := h.Heartbeat("web", running("b")); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestLostPlanIsSentAgain(t *testing.T) {
	h, p := startPlan(t)
	again := h.Heartbeat("web", running("a"))
	if again == nil || again.ID != p.ID {
		t.Errorf("plan = %+v, want %s again", again, p.ID)
	}
}

func TestRollbackIsNotRetried(t *testing.T) {
	h, p := startPlan(t)
	if err := h.Finish("web", p.ID, agent.RolledBack); err != nil {
		t.Fatal(err)
	}
	if got := h.Desired("web"); got != "a" {
		t.Errorf("desired = %q, want a", got)
	}
	if again := h.Heartbeat("web", running("a")); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestFailureWaitsForAPerson(t *testing.T) {
	h, p := startPlan(t)
	if err := h.Finish("web", p.ID, agent.Failed); err != nil {
		t.Fatal(err)
	}
	if again := h.Heartbeat("web", running("")); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
}

func TestNewerRequestSurvivesARollback(t *testing.T) {
	h, p := startPlan(t)
	h.SetDesired("web", "c")
	if err := h.Finish("web", p.ID, agent.RolledBack); err != nil {
		t.Fatal(err)
	}
	next := h.Heartbeat("web", running("a"))
	if next == nil || next.To != "c" {
		t.Errorf("plan = %+v, want a plan to c", next)
	}
}

func TestCrashAfterUpgradeClosesThePlan(t *testing.T) {
	h, p := startPlan(t)
	if again := h.Heartbeat("web", running("b")); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
	if err := h.Finish("web", p.ID, agent.Succeeded); err == nil {
		t.Error("Finish on a closed plan should return an error")
	}
}

func TestRevertCancelsThePlan(t *testing.T) {
	h, p := startPlan(t)
	h.SetDesired("web", "a") // changed my mind

	if again := h.Heartbeat("web", running("a")); again != nil {
		t.Errorf("plan = %+v, want nil", again)
	}
	if err := h.Finish("web", p.ID, agent.Succeeded); err == nil {
		t.Error("Finish on a cancelled plan should return an error")
	}
}
