package agent

import (
	"context"
	"time"
)

// Runtime manages container images and service lifecycles.
type Runtime interface {
	// Pull downloads the requested image.
	Pull(ctx context.Context, image string) error
	// Running returns the running image or ("", nil) if no container is running.
	Running(ctx context.Context, service string) (string, error)
	// Start starts the service with the given image.
	Start(ctx context.Context, service, image string) error
	// Stop stops the service container.
	Stop(ctx context.Context, service string) error
}

// HealthChecker reports whether a service is healthy. It is used to determine whether a deployment plan has succeeded.
type HealthChecker interface {
	// Healthy checks the service once and should respect context cancellation.
	Healthy(ctx context.Context, service string) bool
}

// Status describes the outcome of a deployment attempt.
type Status int

const (
	// Succeeded means the target was already running or passed its health check.
	Succeeded Status = iota
	// RolledBack means the previous image restarted after deployment failed.
	RolledBack
	// Failed means the deployment failed without a successful rollback.
	Failed
)

// String returns the human-readable deployment status.
func (s Status) String() string {
	switch s {
	case Succeeded:
		return "succeeded"
	case RolledBack:
		return "rolled_back"
	case Failed:
		return "failed"
	default:
		return "unknown"
	}
}

// Result records the outcome of applying a plan.
type Result struct {
	// Status describes the outcome of a deployment attempt.
	Status Status
	// Reason explains the outcome.
	Reason string
}

// ApplyPlan pulls the target image and replaces the expected running version.
// It skips replacement if the target is already running and attempts rollback
// if startup or the health check fails. An empty from indicates a first deployment.
func ApplyPlan(ctx context.Context, rt Runtime, hc HealthChecker, service,
	from, to string, timeout time.Duration) Result {

	// Pull the desired image
	if err := rt.Pull(ctx, to); err != nil {
		return Result{
			Status: Failed,
			Reason: "failed to pull image: " + err.Error(),
		}
	}

	// Check the running image before changing anything.
	curr, err := rt.Running(ctx, service)
	if err != nil {
		return Result{
			Status: Failed,
			Reason: "failed to check running container: " + err.Error(),
		}
	}

	if curr == to {
		return Result{
			Status: Succeeded,
			Reason: "desired version is already running",
		}
	}

	if curr != from {
		return Result{Status: Failed, Reason: "running " + curr + ", but plan expected " + from}
	}

	// Stop the old container if one exists.
	if curr != "" {
		if err := rt.Stop(ctx, service); err != nil {
			return Result{
				Status: Failed,
				Reason: "failed to stop running container: " + err.Error(),
			}
		}
	}

	// Start the new container
	if err := rt.Start(ctx, service, to); err != nil {
		return rollback(ctx, rt, hc, service, from, "failed to start new container: "+err.Error(), timeout)
	}
	if waitHealthy(ctx, hc, service, timeout) {
		return Result{Status: Succeeded, Reason: "new container is healthy"}
	}
	if err := ctx.Err(); err != nil {
		return rollback(ctx, rt, hc, service, from, "health check interrupted: "+err.Error(), timeout)
	}
	return rollback(ctx, rt, hc, service, from, "health check timed out", timeout)
}

// waitHealthy checks immediately, then once per second until the deadline.
func waitHealthy(ctx context.Context, hc HealthChecker, service string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for ctx.Err() == nil {
		if hc.Healthy(ctx, service) {
			return ctx.Err() == nil
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return false
}

// rollback makes one bounded recovery attempt even if shutdown canceled the plan.
func rollback(ctx context.Context, rt Runtime, hc HealthChecker, service, from, why string, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second+timeout)
	defer cancel()

	// A failed start may have left no container to stop. Still try to restore from.
	if err := rt.Stop(ctx, service); err != nil {
		why += "; stop during rollback: " + err.Error()
	}
	if from == "" {
		return Result{
			Status: Failed,
			Reason: why + "; no previous image to restore",
		}
	}
	if err := rt.Start(ctx, service, from); err != nil {
		return Result{Status: Failed, Reason: why + "; failed to restore " + from + ": " + err.Error()}
	}

	if !waitHealthy(ctx, hc, service, timeout) {
		return Result{Status: Failed, Reason: why + "; restored " + from + " but it is not healthy"}
	}

	return Result{Status: RolledBack, Reason: why + "; restored " + from}
}
