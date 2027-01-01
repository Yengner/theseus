# 006: How a pin moves one feature

A pin is for the whole feature. Here the reports page and its API both use old, so they stay together.

```text
Router
  ├── New (3001)
  │     ├── /login
  │     ├── /dashboard
  │     ├── /settings
  │     └── /profile
  └── Old (3002)
        ├── /reports
        └── /api/reports
```

## Where the router gets the list

```text
CLI or automatic rescue ──► Hub ──► SQLite
                             │
                       current pin list
                             ▼
                           Router ──► ~/.theseus/deepvisor/pins.json
```

The router keeps refreshing its list from the hub. If the hub is down when it starts, it uses the saved copy. If it has neither, it refuses to start, because it can't tell which features have to stay on old.

An automatic switch that's still waiting for the hub is a different case, see [saved switches](009-save_auto_switch.md).

## What changed

First I pinned paths, then whole features by name.

**[`f99acc1`](https://github.com/Yengner/theseus/commit/f99acc1)** Dec 27, +456 −31: feat: let the hub control which paths use the old version

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/pins.go](../../cmd/theseus-router/pins.go) | The router's own copy of the list, saved to a file |
| Added | [internal/hub/pins.go](../../internal/hub/pins.go) | Saves pins, with a reason and history |
| Added | [internal/hub/pins_http.go](../../internal/hub/pins_http.go) | The address for it |
| Added | [internal/api/pins.go](../../internal/api/pins.go) | What a pin looks like |
| Changed | [cmd/mini/main.go](../../cmd/theseus/main.go) | `pin`, `unpin` and `pins` |
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | The paths aren't in the code anymore |
| Changed | [internal/hub/store.go](../../internal/hub/store.go) | Tables for pins |

<details>
<summary>8 more files</summary>

- **Added:** `.mini/pins.json`, [cmd/router/pins_test.go](../../cmd/theseus-router/pins_test.go), [internal/hub/pins_http_test.go](../../internal/hub/pins_http_test.go), [internal/hub/pins_test.go](../../internal/hub/pins_test.go)
- **Changed:** [cmd/router/main_test.go](../../cmd/theseus-router/main_test.go), [cmd/router/version.go](../../cmd/theseus-router/version.go), [cmd/router/version_test.go](../../cmd/theseus-router/version_test.go), [internal/hub/http.go](../../internal/hub/http.go)

</details>

**[`2f992c2`](https://github.com/Yengner/theseus/commit/2f992c2)** Dec 28, +220 −140: feat: pin features by name instead of paths

| | File | What it adds |
|---|---|---|
| Changed | [cmd/router/pins.go](../../cmd/theseus-router/pins.go) | Pins a name like `reports`, not `/reports` and `/api/reports` |
| Changed | [internal/hub/pins.go](../../internal/hub/pins.go) | Same |
| Changed | [internal/api/pins.go](../../internal/api/pins.go) | Same |
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | Reads the feature map to know which path is which feature |
| Changed | [cmd/router/count.go](../../cmd/theseus-router/count.go) | The feature list isn't in the code anymore |
| Changed | [cmd/theseus/routes.go](../../cmd/theseus/routes.go) | `theseus map`, `share` and `unshare` |
| Added | [demo/map.json](../../demo/map.json) | A small map for the demo |

<details>
<summary>10 more files</summary>

- **Changed:** `.theseus/pins.json`, [cmd/router/count_test.go](../../cmd/theseus-router/count_test.go), [cmd/router/main_test.go](../../cmd/theseus-router/main_test.go), [cmd/router/pins_test.go](../../cmd/theseus-router/pins_test.go), [cmd/theseus/main.go](../../cmd/theseus/main.go), [demo/start.sh](../../demo/start.sh), [internal/hub/pins_http.go](../../internal/hub/pins_http.go), [internal/hub/pins_http_test.go](../../internal/hub/pins_http_test.go), [internal/hub/pins_test.go](../../internal/hub/pins_test.go), [internal/hub/store.go](../../internal/hub/store.go)

</details>

**[`4f61ace`](https://github.com/Yengner/theseus/commit/4f61ace)** Dec 28, +199 −3: feat: hub learns feature names from the router

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/report.go](../../cmd/theseus-router/report.go) | The router tells the hub what it sees |
| Added | [internal/hub/router.go](../../internal/hub/router.go) | Keeps the newest report, and knows which features are real |
| Added | [internal/api/router.go](../../internal/api/router.go) | What a report looks like |
| Changed | [internal/hub/pins_http.go](../../internal/hub/pins_http.go) | Says no to a feature that doesn't exist, so a typo can't look like a rollback |

<details>
<summary>4 more files</summary>

- **Changed:** [cmd/router/main.go](../../cmd/theseus-router/main.go), [internal/hub/http.go](../../internal/hub/http.go), [internal/hub/pins_http_test.go](../../internal/hub/pins_http_test.go), [internal/hub/store.go](../../internal/hub/store.go)

</details>
