package api

import "time"

// ServiceStatus is everything the hub knows about one service.
type ServiceStatus struct {
	Service  string       `json:"service"`
	Desired  string       `json:"desired"`   // "" if nothing is wanted
	Running  string       `json:"running"`   // "" if nothing was running
	Healthy  bool         `json:"healthy"`   // as of LastSeen
	LastSeen *time.Time   `json:"last_seen"` // null if the agent never checked in
	Plans    []PlanRecord `json:"plans"`     // newest first
}

// PlanRecord is one past or open plan.
type PlanRecord struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}
