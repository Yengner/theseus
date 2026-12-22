// Package api defines the messages the hub and agent send to each other.
package api

// Desired asks the hub to run an image
type Desired struct {
	Image string `json:"image"`
}

// Heartbeat is the agent saying what it sees right now.
type Heartbeat struct {
	Image   string `json:"image"` // "" if nothing is running
	Healthy bool   `json:"healthy"`
}

// Plan is one change for the agent to make.
type Plan struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

// HeartbeatReply carries a plan, or null when there is nothing to do.
type HeartbeatReply struct {
	Plan *Plan `json:"plan"`
}

// Result is the agent saying how a plan ended.
type Result struct {
	Status string `json:"status"` // one of the constants below
	Reason string `json:"reason"`
}

// Values for Result.Status.
const (
	StatusSucceeded  = "succeeded"
	StatusRolledBack = "rolled_back"
	StatusFailed     = "failed"
)
