# 001: Write it in Go

**Status:** Accepted

## The situation

Mini Apollo needs a hub that is always running, an agent on each server, and a command line tool. The agent has to be easy to put on a machine I don't want to install much on.

## What I chose

Go, for all three programs.

```text
          one Go module
               │
     ┌─────────┼─────────┐
     ▼         ▼         ▼
    hub      agent      mini
  (decides)  (acts)  (command line)
     │         │         │
     └─────────┼─────────┘
               ▼
        shared packages
     planner, docker, health
```

| Program | Responsibility |
|---|---|
| `cmd/theseus` | CLI that lets you control Theseus |
| `cmd/theseus-hub` | Central server that stores state and coordinates decisions |
| `cmd/agent` | Manages running containers and executes deployment plans |
| `cmd/theseus-router` | Routes traffic and monitors feature health |

## Why

- It builds to a single file. Putting the agent on a server means copying that file over.
- Timeouts and cancellation are built in through `context`, and a deploy tool depends on both.
- Docker and Kubernetes are written in Go, so their code and docs are useful examples.
- I want to work in production infrastructure, and Go is used a lot there.

## What else I looked at

| Option | Why not |
| --- | --- |
| Python | I know it well, but every server would need Python and the right packages |
| TypeScript | I already use it for DeepVisor, but every server would need Node |
| Rust | Also builds to one file, but I'd spend more time learning the language than the problem |

## The downside

I'm still learning Go, so I'll be slower at first. Error handling also takes more lines than it would in Python.

## What would change my mind

If I needed a library that only exists in another language, I'd write that one part separately and keep the rest in Go.
