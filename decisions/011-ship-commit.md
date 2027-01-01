# 011: Wait for the router before stopping a copy

**Status:** going with it. There are more steps in between now, like [checking each page](notes/013-health.md) and [the canary](notes/015-canary.md)

A and B are serving the app, and I want to ship C without taking either one away while C builds. Even after the hub saves the change, the router might still be sending people to A or B.

So C starts on a free port and I check its health page directly. Then I ask the router again how B is doing, because the build could've taken a few minutes.

```text
A is old, B is new
        │
        ├── C fails its check ──► Remove C and leave A and B alone
        │
        └── C passes
              ├── B looks healthy ──► Keep C and B, retire A
              └── B has a problem ──► Keep C and A, retire B
```

## When is it safe to stop the spare?

Once I ask the hub to switch, C might already have visitors. If the reply gets lost, I leave all three running.

I only stop the spare copy after:

1. the router says it's using the new pair
2. five seconds pass
3. the router still says the same pair

And the container has to match the service and the port.

A lost reply looks the same whether the hub saved the change or failed before saving it. Removing C on a guess could take down the live app.

## The bad part

- I need room for three copies during a release.
- If a switch gets interrupted, there can be a spare container I have to check by hand.
- Five seconds is enough for short requests, but a long one could still be running.

Goes with the [backup rule](009-ship.md), the [port swap](010-swap-versions.md) and the [shipping guide](../docs/ship.md).

## What changed

Building the image came first, then the full ship.

**[`2276427`](https://github.com/Yengner/theseus/commit/2276427)** Dec 29, +190 −1: feat: build an image from the last commit

| | File | What it adds |
|---|---|---|
| Added | [cmd/theseus/build.go](../cmd/theseus/build.go) | `theseus build`, builds the last commit and not whatever I have open |
| Added | [internal/docker/build.go](../internal/docker/build.go) | Runs the docker build |
| Changed | [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go) | Gets the files of one commit |
| Changed | [internal/fingerprint/config.go](../internal/fingerprint/config.go) | A `build:` section in theseus.yaml |
| Changed | [internal/routes/draft.go](../internal/routes/draft.go) | Keeps that section when Theseus rewrites the file |

<details>
<summary>2 more files</summary>

- **Added:** [cmd/theseus/build_test.go](../cmd/theseus/build_test.go)
- **Changed:** [cmd/theseus/main.go](../cmd/theseus/main.go)

</details>

**[`e000725`](https://github.com/Yengner/theseus/commit/e000725)** Dec 29, +442 −12: feat: ship the last commit with one command

| | File | What it adds |
|---|---|---|
| Changed | [cmd/theseus/ship.go](../cmd/theseus/ship.go) | `theseus ship`, everything on this page |
| Added | [internal/docker/app.go](../internal/docker/app.go) | Starts and stops one copy, and gets its last log lines |
| Changed | [internal/ship/ship.go](../internal/ship/ship.go) | `Next` picks who's new, who's old and which one to stop |
| Changed | [cmd/theseus/build.go](../cmd/theseus/build.go) | Builds the exact commit I started with |
| Added | [cmd/theseus/ship_test.go](../cmd/theseus/ship_test.go) | Tests for the waiting parts |
| Changed | [internal/ship/ship_test.go](../internal/ship/ship_test.go) | Tests for `Next` |

<details>
<summary>8 more files</summary>

- **Added:** [decisions/011-ship-commit.md](011-ship-commit.md)
- **Changed:** `.theseus/versions.json`, [cmd/theseus/main.go](../cmd/theseus/main.go), [docs/agent.md](../docs/agent.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/ship.md](../docs/ship.md), [internal/docker/runtime.go](../internal/docker/runtime.go)

</details>
