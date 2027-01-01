# 010: Move the names instead of restarting the apps

**Status:** going with it

I want to try C while A and B are still serving people. But if new always has to run on port 3001, I'd have to stop B just to free that port.

So C starts on a free port first. Once it works, I tell the hub which two copies the router should use. Every copy keeps its own port, only the names `new` and `old` move.

| Copy | Port | Before | After |
|---|---|---|---|
| A | 3002 | old | Still running, but not in the pair |
| B | 3001 | new | old |
| C | 3003 | Warming up | new |

That's if B passed the [backup check](009-ship.md). If I still need A, then C is new and A stays old.

The hub saves both names together, so nobody reads half a change. The router changes where the *next* request goes, and a request already on its way to B can finish there.

## The bad part

- The hub can accept a change before the router sees it. So I check the router's report and let requests finish before I stop a copy.
- I have to check the apps myself. A valid port can still have nothing on it.

More in [how to switch copies](../docs/ship.md).

## What changed

**[`d7d663d`](https://github.com/Yengner/theseus/commit/d7d663d)** Dec 29, +696 −78: feat: swap versions without stopping the site

| | File | What it adds |
|---|---|---|
| Added | [internal/api/versions.go](../internal/api/versions.go) | What a copy is (commit and port), and which one is new and old |
| Added | [internal/hub/versions.go](../internal/hub/versions.go) | Saves the pair, both at once |
| Added | [cmd/router/running.go](../cmd/theseus-router/running.go) | Keeps the router on the right two copies, and remembers them after a restart |
| Added | [cmd/theseus/versions.go](../cmd/theseus/versions.go) | `theseus versions` to look, `theseus use` to switch by hand |
| Changed | [cmd/router/version.go](../cmd/theseus-router/version.go) | A version can move to another port without dropping requests |
| Changed | [cmd/router/judge.go](../cmd/theseus-router/judge.go) | Forgets old visits after a swap, so the last pair's errors don't count |
| Changed | [internal/health/http.go](../internal/health/http.go) | Can check one address directly |
| Changed | [internal/hub/store.go](../internal/hub/store.go) | A table for the versions |
| Added | [cmd/router/move_test.go](../cmd/theseus-router/move_test.go) | A request that's already going finishes where it is |
| Added | [cmd/router/running_test.go](../cmd/theseus-router/running_test.go) | The pair survives a restart |
| Added | [internal/hub/versions_test.go](../internal/hub/versions_test.go) | Same for the hub |

<details>
<summary>15 more files</summary>

- **Added:** `.theseus/versions.json`, [cmd/router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go), [decisions/010-swap-versions.md](010-swap-versions.md)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [docs/api.md](../docs/api.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [docs/ship.md](../docs/ship.md), [internal/api/router.go](../internal/api/router.go), [internal/hub/http.go](../internal/hub/http.go)

</details>
