# How the router chooses a version

[Architecture](architecture.md) · [Router entry point](../cmd/theseus-router/main.go)

Suppose reports breaks after a release. Pinning `reports` lets people keep
using the old reports page while everyone else gets the latest app.

```text
Browser ──► Router (8090) ──► Look up the path in theseus.map.json
                                    │
                                    ├── /login   ──► new (3001)
                                    └── /reports ──► old (3002), pinned
```

These are the default ports. Every two seconds the router checks the
path I passed with `-health`. I use `/` for GameTime and the default
`/login` for Deepvisor. A copy that refuses to answer is down right
away. A slow one is down after three slow checks in a row. An app can
pass that check while a single feature fails. That's why the router also
counts real visits.

## Following one request

| Question | Where the answer comes from |
|---|---|
| Which feature owns this URL? | The [route table](../internal/routes/table.go) matches the path. |
| Does it have to use old? | [Pins](../cmd/theseus-router/pins.go) and any [rescue in progress](../cmd/theseus-router/rescue.go) guide the choice. |
| Which versions are up? | [choose](../cmd/theseus-router/version.go) prefers new for ordinary traffic and falls back to old. A pinned feature gets 503 if old is down. |
| Did the request fail? | [The recorder](../cmd/theseus-router/count.go) captures the response status and skips cancelled visits. |
| What does the dashboard see? | [Reports](../cmd/theseus-router/report.go) send health and feature counts to the hub, waiting two seconds between attempts. |

## When does Theseus step in?

The [judge](../cmd/theseus-router/judge.go) looks at roughly the last minute.
At least 20 visits must have reached the feature, and at least 11% must
have returned HTTP 500 or higher. For example, 5 failures in 26 visits to
reports is about 19%. A shared feature always needs a person.

Then it compares. For a moment, half the page views go to old and half stay
on new, until each has ten answers.

| New | Old | What happens |
|---|---|---|
| Fails | Works | The feature moves to old |
| Fails | Fails | Nothing moves. It's probably something they share, like the database |
| Fails | 404 | Nothing moves. Old never had this page |
| Works | | Nothing moves. It got better by itself |

- [Request flow](../decisions/notes/005-router-flow.md) covers 503s and static files.
- [Pins](../decisions/notes/006-pins.md) explains what survives a hub outage.
- [Automatic switching](../decisions/notes/007-judge.md) shows the ten-visit trial.

For a local experiment, [fakeapp](../cmd/fakeapp/main.go) can return 500
for a chosen path prefix with `-break` while keeping `/login` healthy.

## What happens when the ports change?

[The router](../cmd/theseus-router/running.go) asks the hub for the pair at startup
and every two seconds. With no pair configured it uses 3001 and 3002.
If the hub is unreachable at startup, it tries `~/.theseus/<service>/versions.json` with the default launcher settings
before falling back to those defaults. A running router keeps its last
pair through an outage.

When the pair changes, the router updates old first, then new. It checks
both addresses, clears the two visit counters and includes the active
pair in its reports. See [how to switch copies](ship.md).

## Recovering a switch

With `theseus start`, the files live beside my key. A manual router uses
its `-state` folder, which defaults to `.theseus` in the working directory.
Each app has its own saved files. That keeps a Deepvisor pin out of GameTime.

```text
~/.theseus/
├── hub.db
├── key
├── deepvisor/   versions.json   pins.json   holds.json
└── gametime/    versions.json   pins.json   holds.json
```

Each app folder also contains `map.json`, rebuilt by `theseus start`, and
`maps/`, where `theseus ship` saves the map of each version. The router reads
the right one when visitors switch, so a new page is watched right away.
State from the older repo-local folders needs a one-time copy.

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
