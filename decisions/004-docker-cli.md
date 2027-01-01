# 004: Run the docker command instead of using the SDK

**Status:** still how it works

The agent has to pull, start, stop and look up containers. From Go I can either run the `docker` command like I would in a terminal, or use Docker's Go SDK.

I'm running the command, and keeping it behind the `Runtime` interface.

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

`ApplyPlan` has no idea which one it's talking to. That's why I can test the rollback in milliseconds, and why I could move to the SDK later by writing one new file.

## Why

- I can copy any command the agent runs, paste it in my terminal and see the same thing.
- No new dependency.
- I only need a few commands.

## What else I looked at

| Option | Good | Why not now |
|---|---|---|
| Docker Go SDK | Typed results and errors, no text to read | More setup and a big dependency for a few calls |
| Docker's HTTP API directly | No dependency | I'd be rebuilding the SDK |

## The bad part

- The server needs the `docker` command installed.
- I have to read text output, which breaks easier than typed results.

## What I learned

My unit tests passed, and then the first real upgrade failed because the container name was still in use. My fake thought stopping a container frees its name. Real Docker keeps the name until the container is removed.

**A fake only knows what I believed when I wrote it.** I still want the fast tests, plus a few against real Docker.

If I ever need live events or have to handle a lot of different Docker errors, I'd move to the SDK.

## What changed

**[`5716552`](https://github.com/Yengner/theseus/commit/5716552)** Dec 21, +373 −8: agent: apply a plan with health check and rollback *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/agent/runtime.go](../internal/agent/runtime.go) | The `Runtime` interface, so the agent doesn't care if Docker is real |
| Added | [internal/agent/agent_test.go](../internal/agent/agent_test.go) | The fake one |

**[`8719ca5`](https://github.com/Yengner/theseus/commit/8719ca5)** Dec 21, +193 −0: docker: run services in uniquely named, labeled containers *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/docker/runtime.go](../internal/docker/runtime.go) | The real one. Runs `docker` and reads what it prints |

**[`2276427`](https://github.com/Yengner/theseus/commit/2276427)** Dec 29, +190 −1: feat: build an image from the last commit *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/docker/build.go](../internal/docker/build.go) | Same idea later on, for building images |

**[`e000725`](https://github.com/Yengner/theseus/commit/e000725)** Dec 29, +442 −12: feat: ship the last commit with one command *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/docker/app.go](../internal/docker/app.go) | And for starting and stopping copies of an app |
