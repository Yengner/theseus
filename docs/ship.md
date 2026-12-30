# Ship the latest commit

[Architecture](architecture.md) · [Decision 009](../decisions/009-ship.md)

Before I ship Deepvisor, I want to know which commit will go live and
which copy I'll have left if reports breaks. From the Deepvisor repo I
check the current pair and the backup decision first.

```bash
theseus versions
theseus ready
```

Those checks leave traffic alone. Once I've checked the prerequisites
below, I run `theseus ship`. It builds the last commit and
switches traffic. I let one switch finish before starting another.

## Did this commit pass?

`theseus ready` tells me whether I can keep the running version as a
backup. The [GitHub rule](commands.md#what-i-want-github-to-confirm)
answers a different question when I run `theseus ship`.

```text
Select a commit ──► Is it on main? ──► Did check pass? ──► Build that commit
                         │ no               │ failed
                         └─────────┬────────┘
                              Stop here
```

An older commit on main can qualify. This checks branch membership and
a check name on the commit. It doesn't prove a PR was reviewed or that
the check came from a particular workflow event. I still start the release
myself.

## Before shipping

- I start Docker and run `theseus start` in another terminal. The CLI needs
  the hub key and a router report from the last 10 seconds with both ports.
- Commit the app and Dockerfile. The [build](../cmd/theseus/build.go)
  uses a Git archive and leaves uncommitted source changes out. It reads
  the build settings named in the local `theseus.yaml`.
- The app listens on 3000 inside the container. I leave two free
  ports for the first ship and one for later ships in the 3001–3020 range.
  Ship skips [ports saved for every app](../decisions/015-start.md), even stopped ones.
- I keep secrets out of `build.args`. Values like `DATABASE_URL` go in the
  runtime env file. Only the names go in `run.args`.

## First ship

With GameTime I check that both health checks point at the same page.
A new config picks `/` if there's no login route. An existing config
without a health field still defaults to `/login`.

| App | In theseus.yaml | When I run the router manually |
|---|---|---|
| GameTime | `health: "/"` | `-health /` |
| Deepvisor | `health: "/login"` | `-health /login` |

`theseus start` passes the configured health path for me.
I need the router reporting, even before I have a pair. If the hub has
no saved versions, `theseus ship gametime` starts two copies from the same
image and checks each one before saving the pair.

```text
First ship       new A     old A     same code, two processes
Next ship        new B     old A     now I can go back to A
```

If either copy fails its check, the CLI tries to clean up before handing
the pair to the hub. Once the hub has a pair, the [backup decision](../decisions/009-ship.md)
applies on later ships. [Why I made first ship different](../decisions/013-first-ship.md).

## How the switch works

```text
Check the selected SHA ──► Build it   ──► Start C on a free port
                                                 │
                                      Check health for up to 60s
                                                 │
                                      Read the router again
                                                 │
                                      Choose the backup
                                                 ▼
Save both roles in the hub ──► Wait up to 20s for the router
                                                 │
                                      Wait 5s and check again
                                                 ▼
                                      Retire the unused copy
```

If the commit is already new, the CLI stops before building. A stale
report also stops the release. If the pair changes during the build,
the CLI leaves the copies running so I can inspect them.

## Which version becomes the backup?

Suppose A is the backup, B is serving traffic, and C is the next release.
If reports only works on A, replacing A with B would lose the working copy.

```text
Before             old = A     new = B
                         │
                  Can we trust B?
                    ├── Yes ──► old = B     new = C
                    └── No  ──► old = A     new = C
```

`theseus ready <service>` reads the hub's overview
and explains the choice without changing either version.

| What the overview shows | Why keep A? |
|---|---|
| Router report older than 10 seconds | We don't know how B is doing now. |
| B is down | It can't take over as the backup. |
| A feature is pinned or switching to A | People may already depend on A. |
| A feature needs human attention | The problem is unresolved. |
| At least 11% of a feature's visits failed | B may be unreliable even if it passed the app health check. |

Unlike the [router's automatic switch](router.md), this check has
no 20-visit minimum. One failure in two visits would keep A. Zero visits
across the app would produce a warning, but wouldn't block promotion on its own.

## What if shipping stops halfway?

If C starts but fails its health check, the CLI attempts to remove it
and prints up to 20 lines of container logs. The previous pair keeps serving.

Once the CLI asks the hub to switch, a timeout can mean the reply got lost.
Check `theseus versions deepvisor` for the saved pair and compare it with
`router.running` in the overview before stopping anything.

```bash
curl -s http://127.0.0.1:7070/v1/services/deepvisor/overview
docker ps -a --filter label=theseus.service=deepvisor
```

A copy I started by hand may still be running. Theseus only removes a
container with matching service and port labels. See [Decision 011](../decisions/011-ship-commit.md).

## Switch copies by hand

For this example I use a sample service called `shop`. Suppose B is on 3001 and C is already running on 3003. Check C directly
and make sure B is safe to keep as the backup before choosing this pair.

```bash
theseus versions shop
theseus ready shop
theseus use shop c@3003 b@3001
```

I use the actual commit IDs in place of `c` and `b`. The first argument after the service
is new and the second is old. If B failed the check, keep A instead with
`theseus use shop c@3003 a@3002`. I have to make that choice myself.

```text
use ──► Hub saves C and B ──► Router picks them up on its next poll
                                     │
                               Router reports
                               what it is using
```

The command prints the hub's saved pair. Check `running` in
`GET /v1/services/shop/router` to confirm the router has caught up.
Keep earlier copies alive until their requests finish. Neither command
starts or stops containers. See [Decision 010](../decisions/010-swap-versions.md).
