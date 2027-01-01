# 015: Start an app from its own repo

**Status:** going with it

I kept typing `gametime`, the map path and `-health /` even though I was already in GameTime and had all of that written in `theseus.yaml`. I just want to open a terminal there, run `theseus start` and see a URL.

```text
GameTime repo    ──► theseus start ──► router on 8090 ──┐
                                                        ├── hub on 7070
Deepvisor repo   ──► theseus start ──► router on 8091 ──┘
```

Those ports are examples, each router looks for a free one. The first window that starts the hub owns it. If I close that window, the other router keeps going from the last thing it knew.

## Checking for a free port wasn't enough

Deepvisor had a copy on 3003, but it was stopped. So GameTime could take that port too, and both apps ended up claiming the same backup port.

Now I ask the hub for every app port it has saved before shipping, and then check what's really listening. On a first ship I also skip the first copy's port, because the hub hasn't saved it yet.

What this doesn't fix:

- an overlap that's already there
- two ships at the same time grabbing the same port

So I ship one app at a time, and check both pairs before restarting a stopped app that shared a port.

## What I kept

Scripts can still say `theseus pins gametime`. Inside the repo I can leave the name out. For now `theseus` by itself opens the grouped help, and the [interactive menu](notes/012-cli.md) is still an idea.

## What changed

Big one, because the hub and router folders got renamed too.

**[`c541612`](https://github.com/Yengner/theseus/commit/c541612)** Dec 29, +815 −213: feat: simplify the CLI with automatic startup and app detection

| | File | What it adds |
|---|---|---|
| Added | [cmd/theseus/start.go](../cmd/theseus/start.go) | `theseus start`, and filling in the app's name by itself |
| Added | [cmd/theseus/help.go](../cmd/theseus/help.go) | The grouped help |
| Changed | [cmd/theseus/ship.go](../cmd/theseus/ship.go) | Skips ports that other apps saved |
| Changed | [internal/hub/versions.go](../internal/hub/versions.go) | Lists every saved port, even for stopped copies |
| Changed | [internal/api/versions.go](../internal/api/versions.go) | The CLI can ask for that list |
| Changed | [internal/hub/http.go](../internal/hub/http.go) | The address for it |
| Added | [cmd/theseus/start_test.go](../cmd/theseus/start_test.go) | Tests for filling in the name |
| Changed | [cmd/theseus/ship_test.go](../cmd/theseus/ship_test.go) | Tests for the ports |
| Moved | `cmd/hub/main.go` → [cmd/theseus-hub/main.go](../cmd/theseus-hub/main.go) | The hub is `theseus-hub` |
| Moved | `cmd/router/main.go` → [cmd/theseus-router/main.go](../cmd/theseus-router/main.go) | The router is `theseus-router`, the whole folder moved |

<details>
<summary>36 more files</summary>

- **Added:** [decisions/013-first-ship.md](013-first-ship.md), [decisions/014-nested-features.md](014-nested-features.md), [decisions/015-start.md](015-start.md), [decisions/notes/012-cli.md](notes/012-cli.md)
- **Changed:** [README.md](../README.md), [cmd/theseus/main.go](../cmd/theseus/main.go), [decisions/001-language.md](001-language.md), [decisions/notes/006-pins.md](notes/006-pins.md), [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md), [demo/start.sh](../demo/start.sh), [docs/api.md](../docs/api.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/commands.md](../docs/commands.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [docs/ship.md](../docs/ship.md), [internal/hub/versions_test.go](../internal/hub/versions_test.go)
- **Moved:** [cmd/router/count.go](../cmd/theseus-router/count.go) → [cmd/theseus-router/count.go](../cmd/theseus-router/count.go), [cmd/router/count_test.go](../cmd/theseus-router/count_test.go) → [cmd/theseus-router/count_test.go](../cmd/theseus-router/count_test.go), [cmd/router/holds_test.go](../cmd/theseus-router/holds_test.go) → [cmd/theseus-router/holds_test.go](../cmd/theseus-router/holds_test.go), [cmd/router/judge.go](../cmd/theseus-router/judge.go) → [cmd/theseus-router/judge.go](../cmd/theseus-router/judge.go), [cmd/router/judge_test.go](../cmd/theseus-router/judge_test.go) → [cmd/theseus-router/judge_test.go](../cmd/theseus-router/judge_test.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go) → [cmd/theseus-router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/move_test.go](../cmd/theseus-router/move_test.go) → [cmd/theseus-router/move_test.go](../cmd/theseus-router/move_test.go), [cmd/router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go) → [cmd/theseus-router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go) → [cmd/theseus-router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go) → [cmd/theseus-router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/router/report.go](../cmd/theseus-router/report.go) → [cmd/theseus-router/report.go](../cmd/theseus-router/report.go), [cmd/router/report_test.go](../cmd/theseus-router/report_test.go) → [cmd/theseus-router/report_test.go](../cmd/theseus-router/report_test.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go) → [cmd/theseus-router/rescue.go](../cmd/theseus-router/rescue.go), [cmd/router/rescue_test.go](../cmd/theseus-router/rescue_test.go) → [cmd/theseus-router/rescue_test.go](../cmd/theseus-router/rescue_test.go), [cmd/router/running.go](../cmd/theseus-router/running.go) → [cmd/theseus-router/running.go](../cmd/theseus-router/running.go), [cmd/router/running_test.go](../cmd/theseus-router/running_test.go) → [cmd/theseus-router/running_test.go](../cmd/theseus-router/running_test.go), [cmd/router/version.go](../cmd/theseus-router/version.go) → [cmd/theseus-router/version.go](../cmd/theseus-router/version.go), [cmd/router/version_test.go](../cmd/theseus-router/version_test.go) → [cmd/theseus-router/version_test.go](../cmd/theseus-router/version_test.go)

</details>
