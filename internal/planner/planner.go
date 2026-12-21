package planner

type State struct {
	Digest  string
	Healthy bool
}

type Plan struct {
	ID       string
	From, To string
}

type Action int

type Decision struct {
	Action   Action
	PlanID   string
	From, To string
	Reason   string
}

// Decision Actions
const (
	DoNothing Action = iota
	Wait
	CreatePlan
	CancelPlan
)

// Decide compares the desired version with the agent's last report.
// reported is nil until the agent has checked in. open is nil when no plan is active.
// Health alone does not trigger a deployment.
func Decide(desired string, reported *State, open *Plan) Decision {
	if desired == "" {
		return Decision{Action: DoNothing, Reason: "no desired version set"}
	}
	if reported == nil {
		return Decision{Action: Wait, Reason: "agent has not checked in"}
	}
	if reported.Digest == desired {
		if open != nil && open.To != desired {
			return Decision{Action: CancelPlan, PlanID: open.ID, Reason: "open plan would replace the desired version already running"}
		}
		return Decision{Action: DoNothing, Reason: "desired version is already running"}
	}
	if open != nil {
		return Decision{Action: Wait, Reason: "deployment plan is already open"}
	}
	return Decision{
		Action: CreatePlan,
		From:   reported.Digest,
		To:     desired,
		Reason: "running version differs from desired version",
	}
}
