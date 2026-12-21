package planner

// State describes the agent's last report.
type State struct {
	// Digest identifies the running image.
	Digest string
	// Healthy reports whether the running service passed its health check.
	Healthy bool
}

// Plan describes a requested image change.
type Plan struct {
	// ID identifies the deployment plan.
	ID string
	// From identifies the expected running image and is empty for a first deployment.
	From string
	// To identifies the target image.
	To string
}

// Action specifies what the hub should do next.
type Action int

// Decision records the planner's recommendation and its rationale.
type Decision struct {
	// Action specifies the recommended next step.
	Action Action
	// PlanID identifies the open plan to cancel for CancelPlan.
	PlanID string
	// From identifies the expected running image and is empty for a first deployment.
	From string
	// To identifies the target image.
	To string
	// Reason explains the outcome.
	Reason string
}

const (
	// DoNothing leaves the current deployment unchanged.
	DoNothing Action = iota
	// Wait defers action until an agent report arrives or an open plan closes.
	Wait
	// CreatePlan requests a deployment from the reported image to the desired image.
	CreatePlan
	// CancelPlan requests cancellation of a stale plan after a revert.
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
