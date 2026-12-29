# Ship the latest commit

[Architecture](architecture.md) · [Decision 009](../decisions/009-ship.md)

Before I ship Deepvisor, I want to know which commit will go live and
which copy I'll have left if reports breaks. From the Deepvisor repo I
check the current pair and the backup decision first.

```bash
theseus versions deepvisor
theseus ready deepvisor
```

Those checks leave traffic alone. Once I've checked the prerequisites
below, I run `theseus ship deepvisor`. It builds the last commit and
switches traffic. I let one switch finish before starting another.

## Before shipping

- Start Docker, the hub and the router on the same machine. The CLI needs
  the hub key and a router report from the last 10 seconds with both ports.
- Commit the app and Dockerfile. The [build](../cmd/theseus/build.go)
  uses a Git archive and leaves uncommitted source changes out. It reads
  the build settings named in the local `theseus.yaml`.
- The app must listen on port 3000 inside its container and serve
  `/login`. Leave a spare local port in the range 3001–3020.

## How the switch works

```text
Read the router's pair ──► Build HEAD ──► Start C on a free port
                                                 │
                                      Check /login for up to 60s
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
