# 005: Give every container its own name

**Status:** both stages are done

Every container for a service had the same name, `mini-web`. On my first real upgrade the old container still had that name, so the new one couldn't start. Then the rollback failed for the same reason and the service was just down.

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

Each container gets a new name every time, and labels say what it is:

```text
name:   mini-web-dnqtdmmrndvs     (different every time)
label:  mini.service = web        (how I find it)
label:  mini.image   = nginx:1.28 (what it runs)
```

I look them up by label, never by name. After [the rename](008-rename.md) it's `theseus-web-…` and `theseus.service`.

### Stage 1: names can't clash

Deploys still stop the old container first, like in [003](003-replace-strategy.md). But stopping a service now removes all of its containers, even the crashed ones.

### Stage 2: both versions at once

A proxy holds the public port, so old and new can run together:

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

This one had to wait, because the proxy has to run all the time and back then the agent quit after one plan. It turned into the router and `theseus ship`, see [010](010-swap-versions.md) and [011](011-ship-commit.md).

## What else I looked at

| Option | Good | Why not |
|---|---|---|
| Remove the old container and reuse one name | Smallest fix | Both versions can never run side by side |
| Rename the old one to `mini-web-old` | Can restart the exact old container | Leaves things to clean up, especially after a crash |

## The bad part

- Names are harder to type, so I find them by label:

  ```bash
  docker ps -a --filter label=theseus.service=web
  ```

- Containers from before this have no labels, so I had to remove those by hand once.

If I ever moved to Kubernetes, it does the names, labels and traffic switching for me.

## What changed

**[`8719ca5`](https://github.com/Yengner/theseus/commit/8719ca5)** Dec 21, +193 −0: docker: run services in uniquely named, labeled containers

| | File | What it adds |
|---|---|---|
| Added | [internal/docker/runtime.go](../internal/docker/runtime.go) | Starts containers with a new name each time and finds them by label |
| Added | [internal/health/http.go](../internal/health/http.go) | A service is healthy when its URL answers with a 2xx |
| Added | [cmd/agent/main.go](../cmd/agent/main.go) | Ties it together so I can run one plan for real |
