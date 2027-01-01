# 003: Stop the old container, then start the new one

**Status:** still how the agent works. `theseus ship` does it the better way now, see [010](010-swap-versions.md)

To upgrade a service I can stop the old container first, or run the new one next to it and move the traffic over. Two containers can't both use port 8080, so running them side by side needs a proxy in front. I didn't have one yet.

So for v1: stop the old one, start the new one. If the new one doesn't get healthy in time, put the old image back.

```text
Pull new image
     │
     ├── Failed → Failed (old service untouched)
     │
     ▼
Check what is running
     │
     ├── Already the new image → Succeeded
     ├── Not what the plan expected → Failed (nothing touched)
     │
     ▼
Stop old container (skipped on a first deploy)
     │
     ▼
Start new image
     │
     ├── Failed ─────────────────┐
     ▼                           │
Check health until the timeout   │
     │                           │
     ├── Healthy → Succeeded     │
     │                           │
     └── Unhealthy ──────────────┤
                                 ▼
                       Stop new container
                                 │
                                 ├── First deploy → Failed
                                 │   (no old image to restore)
                                 ▼
                         Start old image
                                 │
                                 ├── Started and healthy → RolledBack
                                 └── Anything else       → Failed (needs a person)
```

## Why

- Simple enough that I can test every path.
- No proxy and no second port.
- A few seconds of downtime is fine while I'm only running test containers.

The image gets pulled **before** anything stops. So a bad image name or a registry problem never takes the service down.

## The bad part

- Every deploy has a short gap where nothing answers.
- A bad deploy is worse. The service is down for the whole health timeout, plus however long the old image takes to start.

## Gaps

- [x] ~~Rollback isn't verified.~~ `RolledBack` used to mean the old container started, not that it's healthy. Now it runs the health check again first.
- [ ] If Docker stops the old container but can't remove it, the plan says `Failed` and the service stays down.

What would change my mind is any service with real users. Then I'd run both side by side and only switch after the new one is healthy. That's pretty much what happened.

## What changed

**[`5716552`](https://github.com/Yengner/theseus/commit/5716552)** Dec 21, +373 −8: agent: apply a plan with health check and rollback

| | File | What it adds |
|---|---|---|
| Added | [internal/agent/runtime.go](../internal/agent/runtime.go) | `ApplyPlan`, which is the diagram above, and the rollback |
| Added | [internal/agent/agent_test.go](../internal/agent/agent_test.go) | Tests for it with a fake Docker |
| Changed | [internal/planner/planner.go](../internal/planner/planner.go) | Only comments |
| Changed | [internal/planner/planner_test.go](../internal/planner/planner_test.go) | Only a comment |
| Added | [.gitignore](../.gitignore) | First one |

<details>
<summary>1 more file</summary>

- **Changed:** [decisions/002-stale-plans.md](002-stale-plans.md)

</details>

**[`015ad2a`](https://github.com/Yengner/theseus/commit/015ad2a)** Dec 21, +56 −15: agent: apply plans with health checks and rollback

| | File | What it adds |
|---|---|---|
| Changed | [internal/agent/runtime.go](../internal/agent/runtime.go) | Checks health again after a rollback. This is the gap I crossed out |
| Changed | [internal/agent/agent_test.go](../internal/agent/agent_test.go) | Tests for that |
