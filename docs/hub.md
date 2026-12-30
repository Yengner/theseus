# Hub and planner

[Architecture](architecture.md) · [Hub entry point](../cmd/theseus-hub/main.go)

If I ask for v2 and still see v1, did the deploy fail? I can't tell from
the CLI response alone. It tells me the hub saved my request. For a
sample service called `shop`, I check `theseus status shop` for the agent's
last report and the outcome of the plan.

```text
CLI                   Hub                         Agent
 │                     │                            │
 ├── want v2 ─────────►│                            │
 │                     │◄── running v1, healthy ────┤
 │                     ├── plan v1 to v2 ──────────►│
 │                     │                            │ replace container
 │                     │◄── plan result ────────────┤
 │                     │◄── next heartbeat ─────────┤
 └── read status ─────►│                            │
```

## When does the planner create work?

The [planner](../internal/planner/planner.go) compares the requested image,
the latest report and any open plan. Health alone doesn't trigger a deploy.

| Situation | Decision |
|---|---|
| No desired image | Do nothing. |
| No agent report yet | Wait for a heartbeat. |
| Running image matches the request | Cancel a stale plan pointing elsewhere, otherwise do nothing. |
| Images differ and a plan is open | Wait instead of creating a second plan. |
| Images differ and no plan is open | Create a plan. |

## What survives a restart?

The hub listens on `127.0.0.1:7070`. When `theseus start` launches it,
it uses `~/.theseus/hub.db` by default. Running `theseus-hub` directly
uses `theseus.db` in the working directory unless I pass `-db` explicitly.
[SQLite storage](../internal/hub/store.go) keeps deployment state across restarts.
The [router report](../internal/hub/router.go) is replaced on each update,
so check its age before trusting it.

Open `http://127.0.0.1:7070/apps/shop` for the dashboard.
[Status](../internal/hub/status.go) answers “what's deployed?” while the
[overview](../internal/hub/dashboard.go) answers “what's happening to traffic?”

## Which copies are serving traffic?

The [versions endpoint](../internal/hub/versions.go) stores one pair per
service in SQLite. Each copy needs a commit and a distinct port from
1024 through 65535. The hub checks the values without contacting the apps.

| To find out… | Read |
|---|---|
| Which pair did I request? | `theseus versions shop` |
| Which pair did the router last report? | `running` in `GET /v1/services/shop/router` |

These can briefly differ while the router picks up a [manual change](ship.md).

## Reading the dashboard

At `/apps/<service>`, a label such as `new (abc123) is up` identifies the
commit from the latest router report. A missing or unknown commit leaves
just the role and health. After ten seconds without a report, the last
known commit stays visible and health changes to unknown.

The dashboard shows confirmed pins. During an outage, a [local hold](router.md#recovering-a-switch)
can already be serving traffic. The history records when the hub accepted
the pin, which may be later than the switch.

## Moving an older setup

Before the first switch to `theseus start`, I check which database my old
hub has open. On this Mac I can find the PID with
`lsof -nP -iTCP:7070 -sTCP:LISTEN`, then use `lsof -p <pid> | grep .db`.

With both old processes stopped, I copy the database to `~/.theseus/hub.db`
and the per-app folders into `~/.theseus/`. I keep the originals. If the
destination already has data, I compare the two before choosing either.

After starting GameTime I compare `theseus versions` with the pair I
wrote down before stopping. A blank pair means I need to check the
database path before I ship. If both apps still claim 3003, I keep
Deepvisor stopped until [the overlap is gone](../decisions/015-start.md).
