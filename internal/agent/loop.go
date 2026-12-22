package agent

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Assignment is a plan the hub handed to this agent.
type Assignment struct {
	ID, From, To string
}

// Hub is everything the agent needs from the hub.
// The real version uses HTTP. Tests use a fake.
type Hub interface {
	// Heartbeat reports what is running and returns a plan, or nil.
	Heartbeat(ctx context.Context, service, image string, healthy bool) (*Assignment, error)
	// Report says how a plan ended. A plan the hub already closed is not an error.
	Report(ctx context.Context, service, planID string, res Result) error
}

// Loop checks in with the hub and runs the plans it gets, one at a time.
type Loop struct {
	Hub      Hub
	Runtime  Runtime
	Health   HealthChecker
	Service  string
	Interval time.Duration // time between check-ins
	Timeout  time.Duration // how long a new version has to become healthy
}

// Run repeats until ctx is cancelled. One failed check-in never stops it.
func (l *Loop) Run(ctx context.Context) {
	for {
		if err := l.step(ctx); err != nil && ctx.Err() == nil {
			log.Printf("%s: %v", l.Service, err)
		}
		if !sleep(ctx, l.Interval) {
			return
		}
	}
}

// step does one check-in, plus the plan if the hub sends one.
func (l *Loop) step(ctx context.Context) error {
	image, err := l.Runtime.Running(ctx, l.Service)
	if err != nil {
		return fmt.Errorf("look up container: %w", err)
	}
	healthy := image != "" && l.Health.Healthy(ctx, l.Service)

	plan, err := l.Hub.Heartbeat(ctx, l.Service, image, healthy)
	if err != nil {
		return fmt.Errorf("check in: %w", err) // leave the service alone, try again later
	}
	if plan == nil {
		return nil
	}

	log.Printf("%s: running plan %s, %q to %q", l.Service, plan.ID, plan.From, plan.To)
	res := ApplyPlan(ctx, l.Runtime, l.Health, l.Service, plan.From, plan.To, l.Timeout)
	log.Printf("%s: plan %s %s: %s", l.Service, plan.ID, res.Status, res.Reason)

	return l.report(ctx, plan.ID, res)
}

// report resends the result until the hub answers, waiting longer each time.
func (l *Loop) report(ctx context.Context, planID string, res Result) error {
	const maxWait = 30 * time.Second
	for wait := time.Second; ; wait = min(wait*2, maxWait) {
		err := l.Hub.Report(ctx, l.Service, planID, res)
		if err == nil {
			return nil
		}
		log.Printf("%s: report plan %s: %v, retrying in %s", l.Service, planID, err, wait)
		if !sleep(ctx, wait) {
			return ctx.Err()
		}
	}
}

// sleep waits for d. It returns false if ctx was cancelled first.
func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
