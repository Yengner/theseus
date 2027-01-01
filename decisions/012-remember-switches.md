# 012: Remember a switch until the hub saves it

**Status:** going with it

Reports breaks on new while the hub is offline. The router tries old, sees it works and sends reports there. Cool. But if the router restarts now, the hub's last pin list says nothing about reports, and I'm back on the broken page.

So I save the feature and the reason as soon as old passes the trial. After a restart that gets loaded before the first request.

```text
Old passes the trial ──► Save reports in holds.json
                                │
                         Try to save the pin
                                ├── Failed ──► Keep the hold and retry
                                └── Saved and refreshed ──► Clear the hold
```

It needs its own file because the next refresh replaces `pins.json` with the hub's list. Keeping the waiting switches separate means a refresh can't erase something the hub hasn't heard about yet.

The dashboard also shows the last reported commit for new and old, so I can see which copy was serving reports.

## The bad part

- Recovery depends on the router's local files. If a write fails, the switch still works in memory but a restart may lose it.
- If the file is damaged, I want the router to stop and tell me before it guesses where to send people.

The longer version of how I got here is [note 009](notes/009-save_auto_switch.md). There's also the [router guide](../docs/router.md).

## What changed

**[`3affcc0`](https://github.com/Yengner/theseus/commit/3affcc0)** Dec 29, +508 −11: feat: remember automatic switches after a restart

| | File | What it adds |
|---|---|---|
| Changed | [cmd/router/rescue.go](../cmd/theseus-router/rescue.go) | Saves and loads the switches that are still waiting for the hub |
| Changed | [cmd/router/main.go](../cmd/theseus-router/main.go) | Loads them before taking any requests |
| Added | [cmd/router/holds_test.go](../cmd/theseus-router/holds_test.go) | Restart, damaged file, failed save, and a hold turning into a real pin |
| Changed | [internal/hub/dashboard.html](../internal/hub/dashboard.html) | Shows the commit for new and old |
| Added | [README.md](../README.md) | First README |
| Added | [docs/commands.md](../docs/commands.md) | Every command in one place |
| Added | [decisions/012-remember-switches.md](012-remember-switches.md) | This one |

<details>
<summary>4 more files</summary>

- **Changed:** [decisions/notes/006-pins.md](notes/006-pins.md), [decisions/notes/009-save_auto_switch.md](notes/009-save_auto_switch.md), [docs/hub.md](../docs/hub.md), [docs/router.md](../docs/router.md)

</details>
