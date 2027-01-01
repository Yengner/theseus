# 001: Write it in Go

**Status:** going with it

I need three things here. A hub that's always running, an agent on each server, and a command line tool for me. The agent is the one that matters most for this, because it has to go on machines I don't want to install much on.

So I'm writing all of it in Go.

```text
          one Go module
               │
     ┌─────────┼─────────┐
     ▼         ▼         ▼
    hub      agent     theseus
  (decides)  (acts)  (command line)
     │         │         │
     └─────────┼─────────┘
               ▼
        shared packages
     planner, docker, health
```

The router came a few days later, so now it's four programs:

| Program | What it does |
|---|---|
| `cmd/theseus` | The CLI, how I control everything |
| `cmd/theseus-hub` | Saves the state and makes the decisions |
| `cmd/agent` | Runs the containers and carries out the plans |
| `cmd/theseus-router` | Sends the traffic and watches how each feature is doing |

## Why Go

- It builds to one file. Putting the agent on a server is just copying that file over.
- Timeouts and cancelling are built in with `context`, and a deploy tool needs both all the time.
- Docker and Kubernetes are written in Go, so I have real code to learn from.
- I want to work in production infrastructure and Go is used a lot there.

## What else I looked at

| Option | Why not |
|---|---|
| Python | I know it well, but every server would need Python and the right packages |
| TypeScript | I already use it for DeepVisor, but every server would need Node |
| Rust | Also one file, but I'd spend more time learning Rust than working on the actual problem |

## The bad part

I'm still learning Go, so I'm slower at first. Also the error handling takes way more lines than Python.

If I ever need a library that only exists in another language, I'd write just that one part separately and keep the rest in Go.

## What changed

**[`14e74bd`](https://github.com/Yengner/theseus/commit/14e74bd)** Dec 20, +164 −0: planner: decide per service, cancel stale plans after a revert *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [go.mod](../go.mod) | Starts the Go module. It was still called mini-apollo here |

**[`8719ca5`](https://github.com/Yengner/theseus/commit/8719ca5)** Dec 21, +193 −0: docker: run services in uniquely named, labeled containers *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [cmd/agent/main.go](../cmd/agent/main.go) | The agent, the first program I could run |

**[`4fa6a2b`](https://github.com/Yengner/theseus/commit/4fa6a2b)** Dec 21, +204 −1: hub: serve desired state, heartbeats, and results over HTTP *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [cmd/hub/main.go](../cmd/theseus-hub/main.go) | The hub |

**[`1a66761`](https://github.com/Yengner/theseus/commit/1a66761)** Dec 22, +342 −12: hub: keep the old version after a failed deploy *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [cmd/mini/main.go](../cmd/theseus/main.go) | The CLI, back when it was called `mini` |

**[`9837487`](https://github.com/Yengner/theseus/commit/9837487)** Dec 23, +82 −0: feat: route pinned features to the old version *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/main.go](../cmd/theseus-router/main.go) | The router |
