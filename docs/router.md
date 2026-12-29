# How the router chooses a version

[Architecture](architecture.md) · [Router entry point](../cmd/router/main.go)

Suppose reports breaks after a release. Pinning `reports` lets people keep
using the old reports page while everyone else gets the latest app.

```text
Browser ──► Router (8090) ──► Look up the path in theseus.map.json
                                    │
                                    ├── /login   ──► new (3001)
                                    └── /reports ──► old (3002), pinned
```

The diagram uses the default ports. The router checks each version's `/login` every two seconds. An app can
pass that check while a single feature fails. That's why the router also
counts real visits.

## Following one request

| Question | Where the answer comes from |
|---|---|
| Which feature owns this URL? | The [route table](../internal/routes/table.go) matches the path. |
| Does it have to use old? | [Pins](../cmd/router/pins.go) and any [rescue in progress](../cmd/router/rescue.go) guide the choice. |
| Which versions are up? | [choose](../cmd/router/version.go) prefers new for ordinary traffic and falls back to old. A pinned feature gets 503 if old is down. |
| Did the request fail? | [The recorder](../cmd/router/count.go) captures the response status and skips cancelled visits. |
| What does the dashboard see? | [Reports](../cmd/router/report.go) send health and feature counts to the hub, waiting two seconds between attempts. |

## When does Theseus step in?

The [judge](../cmd/router/judge.go) looks at roughly the last minute.
At least 20 visits must have reached the feature, and at least 11% must
have returned HTTP 500 or higher. If the other features together also
meet both thresholds, the problem may be widespread, so it holds off.

For example, 5 failures in 26 visits to reports is about 19%. If other
features look fine, the router can try old. A shared feature always needs
a person to make that decision.

- [Request flow](../decisions/notes/005-router-flow.md) covers 503s and static files.
- [Pins](../decisions/notes/006-pins.md) explains what survives a hub outage.
- [Automatic switching](../decisions/notes/007-judge.md) shows the ten-visit trial.

For a local experiment, [fakeapp](../cmd/fakeapp/main.go) can return 500
for a chosen path prefix with `-break` while keeping `/login` healthy.

## What happens when the ports change?

[The router](../cmd/router/running.go) asks the hub for the pair at startup
and every two seconds. With no pair configured it uses 3001 and 3002.
If the hub is unreachable at startup, it tries `.theseus/versions.json`
before falling back to those defaults. A running router keeps its last
pair through an outage.

When the pair changes, the router updates old first, then new. It checks
both addresses, clears the two visit counters and includes the active
pair in its reports. See [how to switch copies](ship.md).

## Recovering a switch

The router stores three files under `.theseus/` in its working directory.
Restart it from that same directory. Give each router its own directory
because the filenames are shared across service names.

| File | What it remembers |
|---|---|
| `versions.json` | The last pair of commits and ports. |
| `pins.json` | The hub's most recent list of confirmed pins. |
| `holds.json` | Features that passed the trial on old but still need a confirmed pin, with the reason for each switch. |

Suppose reports passes its trial during a hub outage. The router writes
`{"reports":"5 of 26 visits failed"}` to the holds file. A restart restores
reports to old for reads and writes. Trials still in progress aren't saved.
Every two seconds the router retries pending pins. Once the hub accepts
reports and the router refreshes its pin list, the router removes that
hold. With no pending switches the file contains `{}`.

A missing holds file is normal on first startup. If the file can't be read
or decoded, startup stops. Inspect the file and restore a valid copy before
restarting. If saving fails while serving traffic, the router logs the
error and keeps the switch in memory. See [Decision 012](../decisions/012-remember-switches.md).
