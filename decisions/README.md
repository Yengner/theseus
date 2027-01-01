# Decisions and notes

Decisions are what I chose and why. Notes are me working things out, what broke, and how stuff works. Each one ends with **What changed**, so I can follow which files came out of it.

## Decisions

| | |
|---|---|
| [001](001-language.md) | Write it in Go |
| [002](002-stale-plans.md) | Cancel a waiting plan after I change my mind |
| [003](003-replace-strategy.md) | Stop the old container, then start the new one |
| [004](004-docker-cli.md) | Run the docker command instead of using the SDK |
| [005](005-unique-containers.md) | Give every container its own name |
| [006](006-existing-tools.md) | Keep building, but reuse what already exists |
| [007](007-sqlite.md) | Save the hub's data in SQLite |
| [008](008-rename.md) | Rename the project to Theseus |
| [009](009-ship.md) | Check new before making it the backup |
| [010](010-swap-versions.md) | Move the names instead of restarting the apps |
| [011](011-ship-commit.md) | Wait for the router before stopping a copy |
| [012](012-remember-switches.md) | Remember a switch until the hub saves it |
| [013](013-first-ship.md) | Give each app its own first ship |
| [014](014-nested-features.md) | Let scoring move without moving the whole game |
| [015](015-start.md) | Start an app from its own repo |
| [016](016-lane-picking.md) | Picking a lane |

## Notes

| | |
|---|---|
| [001](notes/001-upgrade-container.md) | Upgrading a real container |
| [002](notes/002-SQLite.md) | What does a hub restart break? |
| [003](notes/003-known-gaps.md) | Known gaps |
| [004](notes/004-rules.md) | Three things I keep mixing up |
| [005](notes/005-router-flow.md) | How a request reaches the app |
| [006](notes/006-pins.md) | How a pin moves one feature |
| [007](notes/007-judge.md) | When a feature starts failing |
| [009](notes/009-save_auto_switch.md) | What if I restart the router while the hub is down? |
| [010](notes/010-secret-key.md) | Changing the hub needs a secret key |
| [011](notes/011-updated-undertsanding.md) | How the CLI, agent and router share the API |
| [012](notes/012-cli.md) | What I want to type when I open GameTime |
| [013](notes/013-health.md) | Check each feature before anyone sees it |
| [014](notes/014-version-skew.md) | When the page and the API are different versions |
| [015](notes/015-canary.md) | Canary releases |

## Every commit

Oldest first. Open one to see its files. File names are what they were back then, and the links go to where the file is now: `cmd/mini` is `cmd/theseus`, `cmd/hub` is `cmd/theseus-hub` and `cmd/router` is `cmd/theseus-router`.

### Dec 20

**[`14e74bd`](https://github.com/Yengner/theseus/commit/14e74bd)** planner: decide per service, cancel stale plans after a revert

The start. Decides what to do for each service, and cancels a plan I backed out of. Written up in [001](001-language.md), [002](002-stale-plans.md).

<details>
<summary>4 added, +164 −0</summary>

- **Added:** [decisions/002-stale-plans.md](002-stale-plans.md), [go.mod](../go.mod), [internal/planner/planner.go](../internal/planner/planner.go), [internal/planner/planner_test.go](../internal/planner/planner_test.go)

</details>

### Dec 21

**[`5716552`](https://github.com/Yengner/theseus/commit/5716552)** agent: apply a plan with health check and rollback

The agent can run a plan, check health and roll back. Written up in [003](003-replace-strategy.md), [004](004-docker-cli.md).

<details>
<summary>3 added, 3 changed, +373 −8</summary>

- **Added:** [.gitignore](../.gitignore), [internal/agent/agent_test.go](../internal/agent/agent_test.go), [internal/agent/runtime.go](../internal/agent/runtime.go)
- **Changed:** [decisions/002-stale-plans.md](002-stale-plans.md), [internal/planner/planner.go](../internal/planner/planner.go), [internal/planner/planner_test.go](../internal/planner/planner_test.go)

</details>

**[`015ad2a`](https://github.com/Yengner/theseus/commit/015ad2a)** agent: apply plans with health checks and rollback

Rollback checks health again before saying it worked. Written up in [003](003-replace-strategy.md).

<details>
<summary>2 changed, +56 −15</summary>

- **Changed:** [internal/agent/agent_test.go](../internal/agent/agent_test.go), [internal/agent/runtime.go](../internal/agent/runtime.go)

</details>

**[`8719ca5`](https://github.com/Yengner/theseus/commit/8719ca5)** docker: run services in uniquely named, labeled containers

Real Docker containers, each with its own name. Written up in [001](001-language.md), [004](004-docker-cli.md), [005](005-unique-containers.md), [note 001](notes/001-upgrade-container.md).

<details>
<summary>3 added, +193 −0</summary>

- **Added:** [cmd/agent/main.go](../cmd/agent/main.go), [internal/docker/runtime.go](../internal/docker/runtime.go), [internal/health/http.go](../internal/health/http.go)

</details>

**[`5a65308`](https://github.com/Yengner/theseus/commit/5a65308)** docs: record design decisions 001-006

Wrote down the first six decisions. Written up in [006](006-existing-tools.md).

<details>
<summary>5 added, 1 changed, +391 −81</summary>

- **Added:** [decisions/001-language.md](001-language.md), [decisions/003-replace-strategy.md](003-replace-strategy.md), [decisions/004-docker-cli.md](004-docker-cli.md), [decisions/005-unique-containers.md](005-unique-containers.md), [decisions/006-existing-tools.md](006-existing-tools.md)
- **Changed:** [decisions/002-stale-plans.md](002-stale-plans.md)

</details>

**[`abf0ba1`](https://github.com/Yengner/theseus/commit/abf0ba1)** hub: hand out plans and record results in mem

The first hub, all in memory. Written up in [002](002-stale-plans.md), [note 001](notes/001-upgrade-container.md).

<details>
<summary>3 added, 1 changed, +230 −3</summary>

- **Added:** [decisions/notes/001-upgrade-container.md](notes/001-upgrade-container.md), [internal/hub/hub.go](../internal/hub/hub.go), [internal/hub/hub_test.go](../internal/hub/hub_test.go)
- **Changed:** [cmd/agent/main.go](../cmd/agent/main.go)

</details>

**[`4fa6a2b`](https://github.com/Yengner/theseus/commit/4fa6a2b)** hub: serve desired state, heartbeats, and results over HTTP

The hub and agent can talk over HTTP. Written up in [001](001-language.md), [note 011](notes/011-updated-undertsanding.md).

<details>
<summary>4 added, 1 changed, +204 −1</summary>

- **Added:** [cmd/hub/main.go](../cmd/theseus-hub/main.go), [internal/api/api.go](../internal/api/api.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/http_test.go](../internal/hub/http_test.go)
- **Changed:** [internal/hub/hub.go](../internal/hub/hub.go)

</details>

### Dec 22

**[`1b7cfe5`](https://github.com/Yengner/theseus/commit/1b7cfe5)** hub: save desired versions and plans in SQLite

The hub survives a restart. Written up in [007](007-sqlite.md), [note 002](notes/002-SQLite.md).

<details>
<summary>2 added, 6 changed, +292 −118</summary>

- **Added:** [go.sum](../go.sum), [internal/hub/store.go](../internal/hub/store.go)
- **Changed:** [cmd/hub/main.go](../cmd/theseus-hub/main.go), [go.mod](../go.mod), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/http_test.go](../internal/hub/http_test.go), [internal/hub/hub.go](../internal/hub/hub.go), [internal/hub/hub_test.go](../internal/hub/hub_test.go)

</details>

**[`cc9ec4d`](https://github.com/Yengner/theseus/commit/cc9ec4d)** client, loop: agent loops through server to listen to called by the hub, client connects the gateway between hub and agent

The agent keeps running and checks in with the hub. Written up in [note 002](notes/002-SQLite.md), [note 003](notes/003-known-gaps.md).

<details>
<summary>5 added, 1 changed, +281 −17</summary>

- **Added:** [decisions/notes/002-SQLite.md](notes/002-SQLite.md), [decisions/notes/003-known-gaps.md](notes/003-known-gaps.md), [internal/agent/loop.go](../internal/agent/loop.go), [internal/agent/loop_test.go](../internal/agent/loop_test.go), [internal/api/client.go](../internal/api/client.go)
- **Changed:** [cmd/agent/main.go](../cmd/agent/main.go)

</details>

**[`1a66761`](https://github.com/Yengner/theseus/commit/1a66761)** hub: keep the old version after a failed deploy

A failed deploy goes back to the old version and stays there. Also the first CLI. Written up in [001](001-language.md), [note 004](notes/004-rules.md).

<details>
<summary>5 added, 5 changed, +342 −12</summary>

- **Added:** [cmd/mini/main.go](../cmd/theseus/main.go), [decisions/007-sqlite.md](007-sqlite.md), [internal/api/status.go](../internal/api/status.go), [internal/hub/status.go](../internal/hub/status.go), [internal/hub/status_test.go](../internal/hub/status_test.go)
- **Changed:** [internal/api/client.go](../internal/api/client.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/hub.go](../internal/hub/hub.go), [internal/hub/hub_test.go](../internal/hub/hub_test.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

### Dec 23

**[`9837487`](https://github.com/Yengner/theseus/commit/9837487)** feat: route pinned features to the old version

The first router, sends some paths to old. Written up in [001](001-language.md), [note 005](notes/005-router-flow.md).

<details>
<summary>2 added, +82 −0</summary>

- **Added:** [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go)

</details>

**[`938a939`](https://github.com/Yengner/theseus/commit/938a939)** feat: add feature fingerprints and version router

Fingerprints, so I can see which features changed between two commits. Written up in [note 005](notes/005-router-flow.md).

<details>
<summary>6 added, 5 changed, +543 −7</summary>

- **Added:** [cmd/mini/fingerprint.go](../cmd/theseus/fingerprint.go), [decisions/notes/004-rules.md](notes/004-rules.md), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/fingerprint/fingerprint.go](../internal/fingerprint/fingerprint.go), [internal/fingerprint/fingerprint_test.go](../internal/fingerprint/fingerprint_test.go), [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go)
- **Changed:** [.gitignore](../.gitignore), [cmd/mini/main.go](../cmd/theseus/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [go.mod](../go.mod), [go.sum](../go.sum)

</details>

### Dec 27

**[`c883b77`](https://github.com/Yengner/theseus/commit/c883b77)** feat: send traffic to the old version when the new one crashes

If new crashes, people go to old. Written up in [note 005](notes/005-router-flow.md).

<details>
<summary>3 added, 1 changed, +145 −7</summary>

- **Added:** [cmd/router/version.go](../cmd/theseus-router/version.go), [cmd/router/version_test.go](../cmd/theseus-router/version_test.go), [decisions/notes/005-router-flow.md](notes/005-router-flow.md)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go)

</details>

**[`f99acc1`](https://github.com/Yengner/theseus/commit/f99acc1)** feat: let the hub control which paths use the old version

Pins live in the hub now, not in the code. Written up in [note 006](notes/006-pins.md).

<details>
<summary>8 added, 7 changed, +456 −31</summary>

- **Added:** `.mini/pins.json`, [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go), [internal/api/pins.go](../internal/api/pins.go), [internal/hub/pins.go](../internal/hub/pins.go), [internal/hub/pins_http.go](../internal/hub/pins_http.go), [internal/hub/pins_http_test.go](../internal/hub/pins_http_test.go), [internal/hub/pins_test.go](../internal/hub/pins_test.go)
- **Changed:** [cmd/mini/main.go](../cmd/theseus/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/version.go](../cmd/theseus-router/version.go), [cmd/router/version_test.go](../cmd/theseus-router/version_test.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`7a1976c`](https://github.com/Yengner/theseus/commit/7a1976c)** refactor: rename the project to Theseus

Mini Apollo is Theseus. Written up in [008](008-rename.md).

<details>
<summary>2 added, 17 changed, 3 moved, +99 −50</summary>

- **Added:** [decisions/008-rename.md](008-rename.md), [decisions/notes/006-pins.md](notes/006-pins.md)
- **Changed:** [cmd/agent/main.go](../cmd/agent/main.go), [cmd/hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/router/version.go](../cmd/theseus-router/version.go), [go.mod](../go.mod), [internal/api/client.go](../internal/api/client.go), [internal/docker/runtime.go](../internal/docker/runtime.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/health/http.go](../internal/health/http.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/hub.go](../internal/hub/hub.go), [internal/hub/hub_test.go](../internal/hub/hub_test.go), [internal/hub/pins_http.go](../internal/hub/pins_http.go), [internal/hub/status.go](../internal/hub/status.go), [internal/hub/status_test.go](../internal/hub/status_test.go)
- **Moved:** `.mini/pins.json` → `.theseus/pins.json`, [cmd/mini/fingerprint.go](../cmd/theseus/fingerprint.go) → [cmd/theseus/fingerprint.go](../cmd/theseus/fingerprint.go), [cmd/mini/main.go](../cmd/theseus/main.go) → [cmd/theseus/main.go](../cmd/theseus/main.go)

</details>

**[`3bf96e0`](https://github.com/Yengner/theseus/commit/3bf96e0)** feat: switch a broken feature back to the old version automatically

The router notices a broken feature and moves it back by itself. Written up in [note 007](notes/007-judge.md).

<details>
<summary>8 added, 4 changed, +506 −5</summary>

- **Added:** [cmd/fakeapp/main.go](../cmd/fakeapp/main.go), [cmd/router/count.go](../cmd/theseus-router/count.go), [cmd/router/count_test.go](../cmd/theseus-router/count_test.go), [cmd/router/judge.go](../cmd/theseus-router/judge.go), [cmd/router/judge_test.go](../cmd/theseus-router/judge_test.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go), [cmd/router/rescue_test.go](../cmd/theseus-router/rescue_test.go), [decisions/notes/007-judge.md](notes/007-judge.md)
- **Changed:** `.theseus/pins.json`, [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/theseus/fingerprint.go](../cmd/theseus/fingerprint.go)

</details>

**[`b10be85`](https://github.com/Yengner/theseus/commit/b10be85)** update: decreased wait time for judge by 8 seconds

Looks for trouble every 2 seconds, it was 10. Written up in [note 007](notes/007-judge.md).

<details>
<summary>1 changed, +1 −1</summary>

- **Changed:** [cmd/router/count.go](../cmd/theseus-router/count.go)

</details>

### Dec 28

**[`c0d94ed`](https://github.com/Yengner/theseus/commit/c0d94ed)** feat: group an app's features and mark the shared ones

Finds every page in a Next.js app, groups them into features and writes `theseus.yaml`. Adds `init`, `routes`, `check` and `merge`, and the demo scripts.

<details>
<summary>11 added, 5 changed, +753 −0</summary>

- **Added:** [cmd/theseus/routes.go](../cmd/theseus/routes.go), [demo/break.sh](../demo/break.sh), [demo/start.sh](../demo/start.sh), [demo/visit.sh](../demo/visit.sh), [internal/routes/check.go](../internal/routes/check.go), [internal/routes/draft.go](../internal/routes/draft.go), [internal/routes/draft_test.go](../internal/routes/draft_test.go), [internal/routes/route_test.go](../internal/routes/route_test.go), [internal/routes/routes.go](../internal/routes/routes.go), [internal/routes/table.go](../internal/routes/table.go), [internal/routes/table_test.go](../internal/routes/table_test.go)
- **Changed:** [.gitignore](../.gitignore), [cmd/router/count.go](../cmd/theseus-router/count.go), [cmd/router/judge.go](../cmd/theseus-router/judge.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go)

</details>

**[`2f992c2`](https://github.com/Yengner/theseus/commit/2f992c2)** feat: pin features by name instead of paths

I pin `reports`, not a list of paths. Written up in [note 006](notes/006-pins.md).

<details>
<summary>1 added, 16 changed, +220 −140</summary>

- **Added:** [demo/map.json](../demo/map.json)
- **Changed:** `.theseus/pins.json`, [cmd/router/count.go](../cmd/theseus-router/count.go), [cmd/router/count_test.go](../cmd/theseus-router/count_test.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/routes.go](../cmd/theseus/routes.go), [demo/start.sh](../demo/start.sh), [internal/api/pins.go](../internal/api/pins.go), [internal/hub/pins.go](../internal/hub/pins.go), [internal/hub/pins_http.go](../internal/hub/pins_http.go), [internal/hub/pins_http_test.go](../internal/hub/pins_http_test.go), [internal/hub/pins_test.go](../internal/hub/pins_test.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`4f61ace`](https://github.com/Yengner/theseus/commit/4f61ace)** feat: hub learns feature names from the router

The router reports what it sees, so the hub knows which features are real. Written up in [note 006](notes/006-pins.md).

<details>
<summary>3 added, 5 changed, +199 −3</summary>

- **Added:** [cmd/router/report.go](../cmd/theseus-router/report.go), [internal/api/router.go](../internal/api/router.go), [internal/hub/router.go](../internal/hub/router.go)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/pins_http.go](../internal/hub/pins_http.go), [internal/hub/pins_http_test.go](../internal/hub/pins_http_test.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`db92ce8`](https://github.com/Yengner/theseus/commit/db92ce8)** feat: add a read-only dashboard

The first dashboard, one page inside the hub. Read only.

<details>
<summary>3 added, 7 changed, +368 −17</summary>

- **Added:** [internal/hub/dashboard.go](../internal/hub/dashboard.go), [internal/hub/dashboard.html](../internal/hub/dashboard.html), [internal/hub/dashboard_test.go](../internal/hub/dashboard_test.go)
- **Changed:** [cmd/router/count.go](../cmd/theseus-router/count.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/report.go](../cmd/theseus-router/report.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go), [cmd/router/rescue_test.go](../cmd/theseus-router/rescue_test.go), [internal/api/router.go](../internal/api/router.go), [internal/hub/http.go](../internal/hub/http.go)

</details>

**[`8a1baf1`](https://github.com/Yengner/theseus/commit/8a1baf1)** fix: notice when a feature fails on the old version

Notices when a pinned feature fails on old too. Written up in [note 007](notes/007-judge.md).

<details>
<summary>1 added, 3 changed, +49 −7</summary>

- **Added:** [cmd/router/report_test.go](../cmd/theseus-router/report_test.go)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/report.go](../cmd/theseus-router/report.go), [internal/hub/dashboard.html](../internal/hub/dashboard.html)

</details>

### Dec 29

**[`57bd399`](https://github.com/Yengner/theseus/commit/57bd399)** docs: plan saving automatic switches

The plan for remembering switches, before the code. Written up in [note 009](notes/009-save_auto_switch.md).

<details>
<summary>1 added, +53 −0</summary>

- **Added:** [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md)

</details>

**[`6ef4e9f`](https://github.com/Yengner/theseus/commit/6ef4e9f)** feat: require a secret key to change the hub

Changing anything in the hub needs the key. Written up in [note 010](notes/010-secret-key.md).

<details>
<summary>4 added, 7 changed, +242 −7</summary>

- **Added:** [decisions/notes/010-secret-key.md](notes/010-secret-key.md), [internal/hub/key.go](../internal/hub/key.go), [internal/hub/key_test.go](../internal/hub/key_test.go), [internal/key/key.go](../internal/key/key.go)
- **Changed:** [cmd/agent/main.go](../cmd/agent/main.go), [cmd/hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [demo/start.sh](../demo/start.sh), [internal/api/client.go](../internal/api/client.go)

</details>

**[`24d0b5c`](https://github.com/Yengner/theseus/commit/24d0b5c)** docs: document system architecture and component workflows, add ship decision and improve diagrams

The docs folder, and better diagrams. Written up in [note 011](notes/011-updated-undertsanding.md).

<details>
<summary>9 added, 4 changed, +448 −80</summary>

- **Added:** [decisions/009-ship.md](009-ship.md), [decisions/notes/011-updated-undertsanding.md](notes/011-updated-undertsanding.md), [docs/agent.md](../docs/agent.md), [docs/api.md](../docs/api.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [docs/ship.md](../docs/ship.md)
- **Changed:** [decisions/001-language.md](001-language.md), [decisions/notes/005-router-flow.md](notes/005-router-flow.md), [decisions/notes/006-pins.md](notes/006-pins.md), [decisions/notes/007-judge.md](notes/007-judge.md)

</details>

**[`d69de2c`](https://github.com/Yengner/theseus/commit/d69de2c)** feat: decide whether new is healthy enough to become old

`theseus ready`, should new become the backup? Written up in [009](009-ship.md).

<details>
<summary>3 added, 11 changed, +207 −15</summary>

- **Added:** [cmd/theseus/ship.go](../cmd/theseus/ship.go), [internal/ship/ship.go](../internal/ship/ship.go), [internal/ship/ship_test.go](../internal/ship/ship_test.go)
- **Changed:** `.theseus/pins.json`, [cmd/hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/report.go](../cmd/theseus-router/report.go), [cmd/router/report_test.go](../cmd/theseus-router/report_test.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [internal/api/client.go](../internal/api/client.go), [internal/api/router.go](../internal/api/router.go), [internal/hub/key.go](../internal/hub/key.go), [internal/hub/key_test.go](../internal/hub/key_test.go)

</details>

**[`2276427`](https://github.com/Yengner/theseus/commit/2276427)** feat: build an image from the last commit

`theseus build`, makes an image from the last commit. Written up in [004](004-docker-cli.md), [011](011-ship-commit.md).

<details>
<summary>3 added, 4 changed, +190 −1</summary>

- **Added:** [cmd/theseus/build.go](../cmd/theseus/build.go), [cmd/theseus/build_test.go](../cmd/theseus/build_test.go), [internal/docker/build.go](../internal/docker/build.go)
- **Changed:** [cmd/theseus/main.go](../cmd/theseus/main.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go), [internal/routes/draft.go](../internal/routes/draft.go)

</details>

**[`d7d663d`](https://github.com/Yengner/theseus/commit/d7d663d)** feat: swap versions without stopping the site

Copies keep their ports, and only the names new and old move. Written up in [010](010-swap-versions.md).

<details>
<summary>10 added, 16 changed, +696 −78</summary>

- **Added:** `.theseus/versions.json`, [cmd/router/move_test.go](../cmd/theseus-router/move_test.go), [cmd/router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go), [cmd/router/running.go](../cmd/theseus-router/running.go), [cmd/router/running_test.go](../cmd/theseus-router/running_test.go), [cmd/theseus/versions.go](../cmd/theseus/versions.go), [decisions/010-swap-versions.md](010-swap-versions.md), [internal/api/versions.go](../internal/api/versions.go), [internal/hub/versions.go](../internal/hub/versions.go), [internal/hub/versions_test.go](../internal/hub/versions_test.go)
- **Changed:** [cmd/router/judge.go](../cmd/theseus-router/judge.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/version.go](../cmd/theseus-router/version.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [docs/api.md](../docs/api.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [docs/ship.md](../docs/ship.md), [internal/api/router.go](../internal/api/router.go), [internal/health/http.go](../internal/health/http.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`e000725`](https://github.com/Yengner/theseus/commit/e000725)** feat: ship the last commit with one command

`theseus ship`, the whole thing in one command. Written up in [004](004-docker-cli.md), [011](011-ship-commit.md).

<details>
<summary>3 added, 11 changed, +442 −12</summary>

- **Added:** [cmd/theseus/ship_test.go](../cmd/theseus/ship_test.go), [decisions/011-ship-commit.md](011-ship-commit.md), [internal/docker/app.go](../internal/docker/app.go)
- **Changed:** `.theseus/versions.json`, [cmd/theseus/build.go](../cmd/theseus/build.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [docs/agent.md](../docs/agent.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/ship.md](../docs/ship.md), [internal/docker/runtime.go](../internal/docker/runtime.go), [internal/ship/ship.go](../internal/ship/ship.go), [internal/ship/ship_test.go](../internal/ship/ship_test.go)

</details>

**[`3affcc0`](https://github.com/Yengner/theseus/commit/3affcc0)** feat: remember automatic switches after a restart

A switch survives a restart even when the hub is down. Written up in [012](012-remember-switches.md).

<details>
<summary>4 added, 7 changed, +508 −11</summary>

- **Added:** [README.md](../README.md), [cmd/router/holds_test.go](../cmd/theseus-router/holds_test.go), [decisions/012-remember-switches.md](012-remember-switches.md), [docs/commands.md](../docs/commands.md)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go), [decisions/notes/006-pins.md](notes/006-pins.md), [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [internal/hub/dashboard.html](../internal/hub/dashboard.html)

</details>

**[`4247a39`](https://github.com/Yengner/theseus/commit/4247a39)** docs: rewrite documentation and working notes for personal development and testing

Rewrote the docs and some notes.

<details>
<summary>10 changed, +174 −171</summary>

- **Changed:** [README.md](../README.md), [decisions/notes/003-known-gaps.md](notes/003-known-gaps.md), [decisions/notes/004-rules.md](notes/004-rules.md), [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md), [decisions/notes/011-updated-undertsanding.md](notes/011-updated-undertsanding.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/commands.md](../docs/commands.md), [docs/hub.md](../docs/hub.md), [docs/ship.md](../docs/ship.md)

</details>

**[`61afe47`](https://github.com/Yengner/theseus/commit/61afe47)** feat: ship apps with their own health page and settings

GameTime can ship too, with its own health page and settings. Written up in [013](013-first-ship.md).

<details>
<summary>1 added, 6 changed, +143 −29</summary>

- **Added:** [internal/routes/write_test.go](../internal/routes/write_test.go)
- **Changed:** [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/version.go](../cmd/theseus-router/version.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [internal/docker/app.go](../internal/docker/app.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/routes/draft.go](../internal/routes/draft.go)

</details>

**[`8a5a31c`](https://github.com/Yengner/theseus/commit/8a5a31c)** feat: split features and keep theseus.yaml up to date

Scoring can be its own feature inside games. Written up in [014](014-nested-features.md).

<details>
<summary>3 added, 7 changed, +275 −26</summary>

- **Added:** [internal/fingerprint/owners.go](../internal/fingerprint/owners.go), [internal/routes/update.go](../internal/routes/update.go), [internal/routes/update_test.go](../internal/routes/update_test.go)
- **Changed:** [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/routes.go](../cmd/theseus/routes.go), [internal/fingerprint/fingerprint.go](../internal/fingerprint/fingerprint.go), [internal/routes/check.go](../internal/routes/check.go), [internal/routes/draft.go](../internal/routes/draft.go), [internal/routes/route_test.go](../internal/routes/route_test.go), [internal/routes/table.go](../internal/routes/table.go)

</details>

**[`c541612`](https://github.com/Yengner/theseus/commit/c541612)** feat: simplify the CLI with automatic startup and app detection

`theseus start`, and the hub and router got their new names. Written up in [008](008-rename.md), [015](015-start.md), [note 012](notes/012-cli.md).

<details>
<summary>7 added, 19 changed, 20 moved, +815 −213</summary>

- **Added:** [cmd/theseus/help.go](../cmd/theseus/help.go), [cmd/theseus/start.go](../cmd/theseus/start.go), [cmd/theseus/start_test.go](../cmd/theseus/start_test.go), [decisions/013-first-ship.md](013-first-ship.md), [decisions/014-nested-features.md](014-nested-features.md), [decisions/015-start.md](015-start.md), [decisions/notes/012-cli.md](notes/012-cli.md)
- **Changed:** [README.md](../README.md), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [cmd/theseus/ship_test.go](../cmd/theseus/ship_test.go), [decisions/001-language.md](001-language.md), [decisions/notes/006-pins.md](notes/006-pins.md), [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md), [demo/start.sh](../demo/start.sh), [docs/api.md](../docs/api.md), [docs/architecture.md](../docs/architecture.md), [docs/cli.md](../docs/cli.md), [docs/commands.md](../docs/commands.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md), [docs/ship.md](../docs/ship.md), [internal/api/versions.go](../internal/api/versions.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/versions.go](../internal/hub/versions.go), [internal/hub/versions_test.go](../internal/hub/versions_test.go)
- **Moved:** [cmd/hub/main.go](../cmd/theseus-hub/main.go) → [cmd/theseus-hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/count.go](../cmd/theseus-router/count.go) → [cmd/theseus-router/count.go](../cmd/theseus-router/count.go), [cmd/router/count_test.go](../cmd/theseus-router/count_test.go) → [cmd/theseus-router/count_test.go](../cmd/theseus-router/count_test.go), [cmd/router/holds_test.go](../cmd/theseus-router/holds_test.go) → [cmd/theseus-router/holds_test.go](../cmd/theseus-router/holds_test.go), [cmd/router/judge.go](../cmd/theseus-router/judge.go) → [cmd/theseus-router/judge.go](../cmd/theseus-router/judge.go), [cmd/router/judge_test.go](../cmd/theseus-router/judge_test.go) → [cmd/theseus-router/judge_test.go](../cmd/theseus-router/judge_test.go), [cmd/router/main.go](../cmd/theseus-router/main.go) → [cmd/theseus-router/main.go](../cmd/theseus-router/main.go), [cmd/router/main_test.go](../cmd/theseus-router/main_test.go) → [cmd/theseus-router/main_test.go](../cmd/theseus-router/main_test.go), [cmd/router/move_test.go](../cmd/theseus-router/move_test.go) → [cmd/theseus-router/move_test.go](../cmd/theseus-router/move_test.go), [cmd/router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go) → [cmd/theseus-router/pin_routes_test.go](../cmd/theseus-router/pin_routes_test.go), [cmd/router/pins.go](../cmd/theseus-router/pins.go) → [cmd/theseus-router/pins.go](../cmd/theseus-router/pins.go), [cmd/router/pins_test.go](../cmd/theseus-router/pins_test.go) → [cmd/theseus-router/pins_test.go](../cmd/theseus-router/pins_test.go), [cmd/router/report.go](../cmd/theseus-router/report.go) → [cmd/theseus-router/report.go](../cmd/theseus-router/report.go), [cmd/router/report_test.go](../cmd/theseus-router/report_test.go) → [cmd/theseus-router/report_test.go](../cmd/theseus-router/report_test.go), [cmd/router/rescue.go](../cmd/theseus-router/rescue.go) → [cmd/theseus-router/rescue.go](../cmd/theseus-router/rescue.go), [cmd/router/rescue_test.go](../cmd/theseus-router/rescue_test.go) → [cmd/theseus-router/rescue_test.go](../cmd/theseus-router/rescue_test.go), [cmd/router/running.go](../cmd/theseus-router/running.go) → [cmd/theseus-router/running.go](../cmd/theseus-router/running.go), [cmd/router/running_test.go](../cmd/theseus-router/running_test.go) → [cmd/theseus-router/running_test.go](../cmd/theseus-router/running_test.go), [cmd/router/version.go](../cmd/theseus-router/version.go) → [cmd/theseus-router/version.go](../cmd/theseus-router/version.go), [cmd/router/version_test.go](../cmd/theseus-router/version_test.go) → [cmd/theseus-router/version_test.go](../cmd/theseus-router/version_test.go)

</details>

**[`cd13e57`](https://github.com/Yengner/theseus/commit/cd13e57)** Only ship commits that are merged and passed on GitHub

Before building, ship asks GitHub if the commit is merged and passed its check. It uses the `gh` program, so Theseus never touches my password.

<details>
<summary>2 added, 9 changed, +319 −13</summary>

- **Added:** [internal/github/github.go](../internal/github/github.go), [internal/github/github_test.go](../internal/github/github_test.go)
- **Changed:** [cmd/theseus/build.go](../cmd/theseus/build.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [docs/commands.md](../docs/commands.md), [docs/ship.md](../docs/ship.md), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go), [internal/routes/draft.go](../internal/routes/draft.go), [internal/routes/write_test.go](../internal/routes/write_test.go)

</details>

**[`7a4c9c3`](https://github.com/Yengner/theseus/commit/7a4c9c3)** Only ship commits that are merged and passed on GitHub

Same name as the one before, but this is only the router's saved files for both apps. They came back out on Dec 31.

<details>
<summary>5 added, +5 −0</summary>

- **Added:** `.theseus/deepvisor/pins.json`, `.theseus/deepvisor/versions.json`, `.theseus/gametime/holds.json`, `.theseus/gametime/pins.json`, `.theseus/gametime/versions.json`

</details>

### Dec 30

**[`81e0086`](https://github.com/Yengner/theseus/commit/81e0086)** Save every ship and show it on a runs page

Every ship is saved with its steps and output, and there's a page to look at them. Values under `run:` are hidden from the output.

<details>
<summary>7 added, 8 changed, +944 −125</summary>

- **Added:** [cmd/theseus/record.go](../cmd/theseus/record.go), [cmd/theseus/record_test.go](../cmd/theseus/record_test.go), [internal/api/runs.go](../internal/api/runs.go), [internal/hub/runs.go](../internal/hub/runs.go), [internal/hub/runs.html](../internal/hub/runs.html), [internal/hub/runs_test.go](../internal/hub/runs_test.go), [internal/hub/style.css](../internal/hub/style.css)
- **Changed:** [cmd/theseus/build.go](../cmd/theseus/build.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go), [internal/hub/dashboard.go](../internal/hub/dashboard.go), [internal/hub/dashboard.html](../internal/hub/dashboard.html), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`d855e8a`](https://github.com/Yengner/theseus/commit/d855e8a)** Fix: Report now checks when new is down and everyone is on old

The report was wrong when new is down and everyone is on old. Written up in [note 007](notes/007-judge.md).

<details>
<summary>2 changed, +18 −1</summary>

- **Changed:** [cmd/theseus-router/report.go](../cmd/theseus-router/report.go), [cmd/theseus-router/report_test.go](../cmd/theseus-router/report_test.go)

</details>

**[`79f4a15`](https://github.com/Yengner/theseus/commit/79f4a15)** Add a web dashboard with a live Overview page

The new dashboard in React, with the Overview page and fake apps for testing.

<details>
<summary>19 added, +2769 −0</summary>

- **Added:** [web/.gitignore](../web/.gitignore), [web/dev/demo.ts](../web/dev/demo.ts), [web/index.html](../web/index.html), [web/package-lock.json](../web/package-lock.json), [web/package.json](../web/package.json), [web/reference/hub-mockup.html](../web/reference/hub-mockup.html), [web/src/App.tsx](../web/src/App.tsx), [web/src/Copies.tsx](../web/src/Copies.tsx), [web/src/Features.tsx](../web/src/Features.tsx), [web/src/Overview.tsx](../web/src/Overview.tsx), [web/src/api.ts](../web/src/api.ts), [web/src/main.tsx](../web/src/main.tsx), [web/src/state.ts](../web/src/state.ts), [web/src/styles.css](../web/src/styles.css), [web/src/time.ts](../web/src/time.ts), [web/src/usePoll.ts](../web/src/usePoll.ts), [web/test/state.test.js](../web/test/state.test.js), [web/tsconfig.json](../web/tsconfig.json), [web/vite.config.ts](../web/vite.config.ts)

</details>

**[`1de570c`](https://github.com/Yengner/theseus/commit/1de570c)** Check every feature on the new copy before anyone sees it

Ship opens every page on the new copy first. The Runs page went in here too. Written up in [note 013](notes/013-health.md).

<details>
<summary>7 added, 13 changed, +822 −30</summary>

- **Added:** [decisions/notes/013-health.md](notes/013-health.md), [internal/precheck/precheck_test.go](../internal/precheck/precheck.go), [internal/routes/examples.go](../internal/routes/examples.go), [web/src/Output.tsx](../web/src/Output.tsx), [web/src/Runs.tsx](../web/src/Runs.tsx), [web/src/output.ts](../web/src/output.ts), [web/test/output.test.js](../web/test/output.test.js)
- **Changed:** [cmd/theseus-router/report_test.go](../cmd/theseus-router/report_test.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [internal/fingerprint/config.go](../internal/fingerprint/config.go), [internal/routes/check.go](../internal/routes/check.go), [internal/routes/draft.go](../internal/routes/draft.go), [internal/routes/write_test.go](../internal/routes/write_test.go), [web/dev/demo.ts](../web/dev/demo.ts), [web/src/App.tsx](../web/src/App.tsx), [web/src/Overview.tsx](../web/src/Overview.tsx), [web/src/api.ts](../web/src/api.ts), [web/src/state.ts](../web/src/state.ts), [web/src/styles.css](../web/src/styles.css), [web/src/time.ts](../web/src/time.ts)

</details>

**[`bf84910`](https://github.com/Yengner/theseus/commit/bf84910)** Removed _test from precheck.go

The file was named like a test, so Go skipped it. Written up in [note 013](notes/013-health.md).

<details>
<summary>1 changed, 1 moved, +2 −3</summary>

- **Changed:** [cmd/theseus/ship.go](../cmd/theseus/ship.go)
- **Moved:** [internal/precheck/precheck_test.go](../internal/precheck/precheck.go) → [internal/precheck/precheck.go](../internal/precheck/precheck.go)

</details>

### Dec 31

**[`3fb25ab`](https://github.com/Yengner/theseus/commit/3fb25ab)** Add gradual canary deployments with automatic rollback and outage overrides

5%, 25%, 50%, then everyone. Written up in [note 014](notes/014-version-skew.md), [note 015](notes/015-canary.md).

<details>
<summary>13 added, 8 changed, +900 −107</summary>

- **Added:** [cmd/theseus-router/canary.go](../cmd/theseus-router/canary.go), [cmd/theseus-router/canary_test.go](../cmd/theseus-router/canary_test.go), [cmd/theseus/canary.go](../cmd/theseus/canary.go), [cmd/theseus/canary_test.go](../cmd/theseus/canary_test.go), [decisions/notes/014-version-skew.md](notes/014-version-skew.md), [decisions/notes/015-canary.md](notes/015-canary.md), [decisions/notes/images/015-canary/traffic-flow.png](notes/images/015-canary/traffic-flow.png), [decisions/notes/images/README.md](notes/images/README.md), [internal/api/canary.go](../internal/api/canary.go), [internal/canary/canary.go](../internal/canary/canary.go), [internal/canary/canary_test.go](../internal/canary/canary_test.go), [internal/hub/canary.go](../internal/hub/canary.go), [internal/hub/canary_test.go](../internal/hub/canary_test.go)
- **Changed:** [cmd/theseus-router/main.go](../cmd/theseus-router/main.go), [cmd/theseus/help.go](../cmd/theseus/help.go), [cmd/theseus/main.go](../cmd/theseus/main.go), [cmd/theseus/ship.go](../cmd/theseus/ship.go), [docs/commands.md](../docs/commands.md), [internal/api/router.go](../internal/api/router.go), [internal/hub/http.go](../internal/hub/http.go), [internal/hub/store.go](../internal/hub/store.go)

</details>

**[`fdfbe32`](https://github.com/Yengner/theseus/commit/fdfbe32)** Stop saving local state in git

Took the router's saved files out of git and ignored the folder. Nothing in the app changed.

<details>
<summary>1 changed, 7 deleted, +1 −7</summary>

- **Changed:** [.gitignore](../.gitignore)
- **Deleted:** `.theseus/deepvisor/pins.json`, `.theseus/deepvisor/versions.json`, `.theseus/gametime/holds.json`, `.theseus/gametime/pins.json`, `.theseus/gametime/versions.json`, `.theseus/pins.json`, `.theseus/versions.json`

</details>
