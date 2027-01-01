# 008: Rename the project to Theseus

**Status:** done

It was called Mini Apollo. Now it's Theseus, and that means everything: the module, command, config file, state folder, database, header, environment variable and Docker names.

The Ship of Theseus gets its parts swapped one at a time, and that's what this does to an app while it's running.

## The bad part

- Containers labeled `mini.*` aren't recognized anymore.
- Anything that still uses the old names has to be updated.

## What changed

Mostly the same find and replace in every file.

**[`7a1976c`](https://github.com/Yengner/theseus/commit/7a1976c)** Dec 27, +99 −50: refactor: rename the project to Theseus

| | File | What it adds |
|---|---|---|
| Moved | `cmd/mini/main.go` → [cmd/theseus/main.go](../cmd/theseus/main.go) | The command is `theseus` now |
| Moved | `cmd/mini/fingerprint.go` → [cmd/theseus/fingerprint.go](../cmd/theseus/fingerprint.go) | Reads `theseus.yaml` instead of `mini.yaml` |
| Moved | `.mini/pins.json` → `.theseus/pins.json` | The state folder |
| Changed | [go.mod](../go.mod) | The module name |
| Changed | [internal/docker/runtime.go](../internal/docker/runtime.go) | Labels and container names start with `theseus` |
| Changed | [cmd/router/main.go](../cmd/theseus-router/main.go) | The header is `X-Theseus-Version` |
| Added | [decisions/008-rename.md](008-rename.md) | This one |
| Added | [decisions/notes/006-pins.md](notes/006-pins.md) | How pins work |

<details>
<summary>14 more files</summary>

- **Changed:** [cmd/agent/main.go](../cmd/agent/main.go), [cmd/hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/router/version.go](../cmd/theseus-router/version.go), [internal/api/client.go](../internal/api/client.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/health/http.go](../internal/health/http.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/hub.go](../internal/hub/hub.go), [internal/hub/hub_test.go](../internal/hub/hub_test.go), [internal/hub/pins_http.go](../internal/hub/pins_http.go), [internal/hub/status.go](../internal/hub/status.go), [internal/hub/status_test.go](../internal/hub/status_test.go)

</details>

**[`c541612`](https://github.com/Yengner/theseus/commit/c541612)** Dec 29, +815 −213: feat: simplify the CLI with automatic startup and app detection *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Moved | `cmd/hub/main.go` → [cmd/theseus-hub/main.go](../cmd/theseus-hub/main.go) | Two days later the hub and router got the name too |
| Moved | `cmd/router/main.go` → [cmd/theseus-router/main.go](../cmd/theseus-router/main.go) | Same, with the rest of its folder |
