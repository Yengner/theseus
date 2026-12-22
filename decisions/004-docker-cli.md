# 004: Run the docker command instead of using the SDK

**Status:** Accepted for v1

## The situation

The agent has to pull, start, stop, and look up containers. From Go, I can run the `docker` command the way I would in a terminal, or use Docker's Go SDK.

## What I chose

Run the `docker` command, and keep it behind the `Runtime` interface.

```text
             ApplyPlan()
                  │
          Runtime interface
      Pull, Running, Start, Stop
             /         \
            ▼           ▼
   docker.Runtime    fakeRuntime
            │           │
            ▼           ▼
    docker command   unit tests
            │        (no Docker needed)
            ▼
      real containers
```

`ApplyPlan` doesn't know which one it's talking to. That's why I can test the rollback logic in milliseconds, and why I could swap in the SDK later by writing one new file.

## Why

- I can copy any command the agent runs, paste it in a terminal, and see the same thing.
- It adds no dependency to the project.
- I only need a few commands.

## What else I looked at

| Option | Good | Why not now |
| --- | --- | --- |
| Docker Go SDK | Typed results and errors, no text to read | More setup and a large dependency for a few calls |
| Docker's HTTP API directly | No dependency | I'd be rebuilding the SDK |

## The downside

- The server needs the `docker` command installed.
- I have to read text output, which is easier to break than typed results.

## What I learned

My unit tests passed, but the first real upgrade failed because the container name was still in use. The fake assumed that stopping a container frees its name. Real Docker keeps the name until the container is removed.

A fake only knows what I believed when I wrote it. I still want the fast tests, plus a few that run against real Docker.

## What would change my mind

If I needed live events or had to handle many kinds of Docker errors, I'd move to the SDK.
