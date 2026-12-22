# 003: Stop the old container, then start the new one

**Status:** Accepted for v1. I plan to replace it once there is a proxy (see 005).

## The situation

To upgrade a service, I can stop the old container first, or run the new one beside it and move traffic over. Two containers can't both use port 8080, so running them side by side needs a proxy in front.

## What I chose

Stop the old one, then start the new one. If the new one doesn't become healthy in time, put the old image back.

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
                                 ├── Started → RolledBack
                                 └── Failed  → Failed (needs a person)
```

## Why

- It's simple enough to test every path.
- It needs no proxy and no second port.
- A few seconds of downtime is fine while I'm only running test containers.

The image is pulled **before** anything stops, so a bad image name or a registry problem never takes the service down.

## The downside

- Every deploy has a short gap where nothing answers.
- A bad deploy is worse. The service is down for the whole health timeout, plus the time the old image takes to start.

## Gaps I know about

- **Rollback isn't verified yet.** `RolledBack` means the old container started, not that it's healthy. I want to run the health check again after a rollback before reporting it.
- **A failed stop isn't recovered.** If Docker stops the old container but can't remove it, the plan reports `Failed` and the service stays down.

## What would change my mind

Any service with real users. At that point I'd run both versions side by side and switch traffic only after the new one is healthy.
