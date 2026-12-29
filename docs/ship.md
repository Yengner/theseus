# Which version should become the backup?

[Architecture](architecture.md) · [Decision 009](../decisions/009-ship.md)

Use `theseus ready` to check the backup choice and `theseus use` to make
a manual switch. There is no automatic `theseus ship` command yet.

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

## Switch copies by hand

Suppose B is on 3001 and C is already running on 3003. Check C directly
and make sure B is safe to keep as the backup before choosing this pair.

```bash
theseus versions shop
theseus ready shop
theseus use shop c@3003 b@3001
```

Replace `c` and `b` with your commits. The first argument after the service
is new and the second is old. If B failed the check, keep A instead with
`theseus use shop c@3003 a@3002`. The command leaves the decision to you.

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
