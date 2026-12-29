# Agent and Docker

[Architecture](architecture.md) · [Agent defaults](../cmd/agent/main.go)

The agent runs on the machine with Docker. It checks in every 10 seconds
by default. Each check-in tells the hub which image is running and whether
the service answers its health check.

```text
Heartbeat ──► No plan? ──► Wait for the next check-in
                  │
               Got a plan
                  ▼
         Pull target and check running image
                  │
         Stop old if present, start target
                  │
         Did it start and pass health checks?
                  ├── Yes ──► Report success
                  └── No  ──► Try to restore the previous image
```

Before stopping anything, the agent checks whether the target is already
running. If so, it reports success. If a different, unexpected image is
running, it stops the deployment without replacing that image.

The default health timeout is 30 seconds. Replacement can interrupt service
because the old container stops before the new one starts. A first deployment
has no previous image to restore.

| Result | What it means |
|---|---|
| `succeeded` | The target was already running or passed the health check. |
| `rolled_back` | The target failed and the agent restored the previous version. |
| `failed` | The plan couldn't complete and there was no successful rollback. |

The [agent loop](../internal/agent/loop.go) retries sending the result before
taking more work. [ApplyPlan](../internal/agent/runtime.go) controls the order
of operations. [Docker](../internal/docker) runs the container commands and
[health](../internal/health) checks the configured URL.

## How this differs from shipping

`theseus deploy` asks the agent to replace one container. [Shipping](ship.md)
runs directly from the CLI and keeps two versions behind the router.
Both paths label containers with the service name. The agent also selects
by the image label, while ship selects by the port label.
