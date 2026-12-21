# 002 — Cancel pending deployments after a revert

## Status

Accepted for the planner. Enforcement requires the hub and agent.

## Context

An agent runs A and the hub schedules A → B. If the operator reverts the desired version to A before the agent starts, the running version matches the request, but the scheduled deployment would undo the revert.

## Decision

Return `CancelPlan` when the reported digest matches the nonempty desired digest and the open plan targets a different digest. If the operator instead requests C while A → B is open, return `Wait`. Reconcile again after the plan closes using the latest report and desired version.

## Consequences

The hub must cancel only the observed plan ID while it is pending and the desired version is unchanged. Cancellation and the agent's claim to start must be mutually exclusive. The agent must start only after a successful claim. If the agent already claimed the plan, let it finish and reconcile again. A revert may then require a deployment back to A.

## Alternatives

Ignoring the open plan lets a pending deployment undo the revert. An agent-side check of the desired version alone leaves a race between checking and starting. Interrupting a running deployment would require a safe rollback protocol.

Pull new image
    │
    ├── Failed → Return failure
    │
    ▼
Stop old service
    │
    ▼
Start new image
    │
    ▼
Check health until timeout
    │
    ├── Healthy → Return success
    │
    └── Unhealthy
            │
            ▼
       Stop new service
            │
            ▼
       Start old image
            │
            ▼
       Verify rollback

             ApplyPlan()
                  │
            Runtime interface
             /           \
    DockerRuntime      FakeRuntime
          │                  │
     Real Docker       Unit tests

     Pull new image
    │
    ├── Failed → Return failure
    │
    ▼
Stop old service
    │
    ▼
Start new image
    │
    ▼
Check health until timeout
    │
    ├── Healthy → Return success
    │
    └── Unhealthy
            │
            ▼
       Stop new service
            │
            ▼
       Start old image
            │
            ▼
       Verify rollback