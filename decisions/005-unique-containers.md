# 005: Give every container its own name

**Status:** Accepted. Stage 1 now, stage 2 after the hub and heartbeat exist.

## The situation

Every container for a service used the same name, `mini-web`. During my first real upgrade, the old container still held that name, so the new one couldn't start. The rollback failed for the same reason, and the service was left down.

```text
Stop old container
     │
     ▼
Container is still there, still named "mini-web"
     │
     ├── Start new version → name already in use
     └── Start old version → name already in use
```

## What I chose

Each container gets a new name, and labels say what it is:

```text
name:   mini-web-dnqtdmmrndvs    (different every time)
label:  mini.service = web       (how I find it)
label:  mini.image   = nginx:1.28 (what it runs)
```

I look containers up by label and never by name.

### Stage 1: now

Deploys still stop the old container first, as described in 003. Names can't clash anymore, and stopping a service removes all of its containers, including crashed ones.

### Stage 2: later

A proxy holds the public port, so both versions can run at once:

```text
            port 8080
                │
                ▼
              proxy
             /     \
     (now)  ▼       ▼  (after it's healthy)
     old container   new container
     private port    private port
```

```text
Start new container beside the old one
     │
     ▼
Check the new one directly
     │
     ├── Unhealthy → Remove the new one
     │               (the old one never stopped)
     ▼
Point the proxy at the new one
     │
     ▼
Let the old one finish its requests, then remove it
```

## What else I looked at

| Option | Good | Why not |
| --- | --- | --- |
| Remove the old container and reuse one name | Smallest fix | Both versions can never run side by side |
| Rename the old one to `mini-web-old` | Can restart the exact old container | Leaves things to clean up, especially after a crash |

## Why the proxy waits

The proxy has to run all the time, and right now the agent exits after one plan. The `Runtime` interface also has to change first, because `Stop` would need to remove one container instead of all of them.

## The downside

- Stage 1 alone doesn't remove downtime. Two containers still can't share port 8080.
- Names are harder to type, so I'll look containers up by label:

```bash
docker ps -a --filter label=mini.service=web
```

- Containers made before this change have no labels, so I have to remove them by hand once.

## What would change my mind

If I moved to Kubernetes, it would handle names, labels, and traffic switching for me.
