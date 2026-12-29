# 012: Remember a switch until the hub saves it

**Status:** Accepted

## The situation

Reports breaks on new while the hub is offline. The router tries old,
sees it works and sends reports there. If the router restarts now, the
hub's last pin list says nothing about reports.

## What I chose

Save the feature and its reason as soon as old passes the trial.
Restore that choice before serving the first request after a restart.

```text
Old passes the trial ──► Save reports in holds.json
                                │
                         Try to save the pin
                                ├── Failed ──► Keep the hold and retry
                                └── Saved and refreshed ──► Clear the hold
```

## Why

The next refresh replaces `pins.json` with the hub's list. Keeping pending
switches separate means a refresh can't erase a decision the hub hasn't
heard about. The dashboard also shows the last reported commit for each
role so I can see which copy was serving reports.

## The downside

Recovery depends on the router's local files. A failed write leaves the
switch active in memory but a restart may lose it. If the file is damaged,
I want the router to stop and tell me before it guesses where to send people.

See [note 009](notes/009-save_auto_switch.md) and the [router guide](../docs/router.md).
