# Which version should become the backup?

[Architecture](architecture.md) · [Decision 009](../decisions/009-ship.md)

**Planned.** The decision is recorded, but the current CLI doesn't have
`theseus ready` or `theseus ship` yet.

Suppose A is the backup, B is serving traffic, and C is the next release.
If reports only works on A, replacing A with B would lose the working copy.

```text
Before             old = A     new = B
                         │
                  Can we trust B?
                    ├── Yes ──► old = B     new = C
                    └── No  ──► old = A     new = C
```

The planned `theseus ready <service>` command would read the hub's overview
and explain the choice without changing either version.

| What the overview shows | Why keep A? |
|---|---|
| Router report older than 10 seconds | We don't know how B is doing now. |
| B is down | It can't take over as the backup. |
| A feature is pinned or switching to A | People may already depend on A. |
| A feature needs human attention | The problem is unresolved. |
| At least 11% of a feature's visits failed | B may be unreliable even if it passed the app health check. |

Unlike the [router's automatic switch](router.md), this proposed check has
no 20-visit minimum. One failure in two visits would keep A. Zero visits
across the app would produce a warning, but wouldn't block promotion on its own.
