package planner

import "testing"

// TestDecide checks planner decisions for different reports and open plans.
func TestDecide(t *testing.T) {
	tests := []struct {
		name     string
		desired  string
		reported *State
		open     *Plan
		want     Decision
	}{
		{
			name:     "running version matches desired",
			desired:  "sha256:aaa",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			want:     Decision{Action: DoNothing},
		},
		{
			name:     "versions differ and no plan is open",
			desired:  "sha256:bbb",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			want:     Decision{Action: CreatePlan, From: "sha256:aaa", To: "sha256:bbb"},
		},
		{
			name:     "versions differ but a plan is already open",
			desired:  "sha256:bbb",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			open:     &Plan{ID: "p1", From: "sha256:aaa", To: "sha256:bbb"},
			want:     Decision{Action: Wait},
		},
		{
			name:     "agent has never checked in",
			desired:  "sha256:bbb",
			reported: nil,
			want:     Decision{Action: Wait},
		},
		{
			name:     "no desired version set",
			desired:  "",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			want:     Decision{Action: DoNothing},
		},
		{
			name:     "plan is open but desired version has changed",
			desired:  "sha256:ccc",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			open:     &Plan{ID: "p1", From: "sha256:aaa", To: "sha256:bbb"},
			want:     Decision{Action: Wait},
		},
		{
			name:     "desired reverted while a stale plan is still open",
			desired:  "sha256:aaa",
			reported: &State{Digest: "sha256:aaa", Healthy: true},
			open:     &Plan{ID: "p1", From: "sha256:aaa", To: "sha256:bbb"},
			want:     Decision{Action: CancelPlan, PlanID: "p1"},
		},
		{
			name:     "right version running but unhealthy",
			desired:  "sha256:aaa",
			reported: &State{Digest: "sha256:aaa", Healthy: false},
			want:     Decision{Action: DoNothing},
		},
		{
			name:     "open plan already targets the running desired version",
			desired:  "sha256:bbb",
			reported: &State{Digest: "sha256:bbb", Healthy: true},
			open:     &Plan{ID: "p1", From: "sha256:aaa", To: "sha256:bbb"},
			want:     Decision{Action: DoNothing},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide(tt.desired, tt.reported, tt.open)

			if got.Reason == "" {
				t.Error("Decide() returned an empty reason")
			}
			if got.Action != tt.want.Action || got.From != tt.want.From || got.To != tt.want.To || got.PlanID != tt.want.PlanID {
				t.Errorf("Decide() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
