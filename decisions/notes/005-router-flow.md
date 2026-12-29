# How a request reaches the app

In this example, `/reports` is pinned to old and `/login` is free to use
either version. A pin keeps people away from a known broken feature.

| Requested path | New app | Old app | Result from choose |
|---|---|---|---|
| `/login` | Up | Up | `newApp` |
| `/login` | Down | Up | `oldApp` |
| `/reports` | Up | Up | `oldApp` |
| `/reports` | Up | Down | `nil` |
| `/login` | Down | Down | `nil` |

```text
Browser request
  └── Router (8090) calls choose()
        ├── No safe version ──► 503 Service Unavailable
        ├── Old selected ─────► Forward to old
        └── New selected
              ├── Ordinary path ──► Forward to new
              └── /_next/static/ ─► Try new first
                                      └── 404? Try old
```

The static file fallback helps a browser that still needs a file from the
previous release. A 404 on an ordinary page doesn't trigger this retry.
See the [router guide](../../docs/router.md).
