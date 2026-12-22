package hub

import (
	"testing"

	"github.com/Yengner/mini-apollo/internal/agent"
)

func TestStatus(t *testing.T) {
	h, p := startPlan(t) // a is running, b is wanted
	finish(t, h, p, agent.RolledBack)

	st, err := h.Status("web")
	if err != nil {
		t.Fatal(err)
	}
	if st.Desired != "a" || st.Running != "a" || !st.Healthy || st.LastSeen == nil {
		t.Errorf("status = %+v, want a wanted, running, and healthy", st)
	}
	if len(st.Plans) != 1 || st.Plans[0].Status != "rolled_back" || st.Plans[0].Reason != "test" {
		t.Errorf("plans = %+v, want one rolled back plan", st.Plans)
	}
}

func TestStatusOfUnknownService(t *testing.T) {
	st, err := newHub(t).Status("nope")
	if err != nil {
		t.Fatal(err)
	}
	if st.LastSeen != nil || st.Desired != "" || len(st.Plans) != 0 {
		t.Errorf("status = %+v, want empty", st)
	}
}
