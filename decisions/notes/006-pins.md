# How a pin moves one feature

A pin applies to the whole feature. In this example, the reports page
and its API both use old so they stay together.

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

The router refreshes its list from the hub. If the hub is unavailable
at startup, it tries the saved copy. Without either source it refuses
to start because it can't tell which features must stay on old.

An automatic switch waiting for the hub to save it is a separate case.
See the [saved switches](009-save_auto_switch.md).
