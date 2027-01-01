# 007: When a feature starts failing

Three parts. The tracker counts visits and errors. The judge decides if one feature looks way worse than it should. The rescuer tests if old really works better.

```text
Visits ──► Tracker (last minute) ──► Judge
                                       ├── Shared feature in trouble? Tell a person
                                       └── Isolated failure? Try old
```

## What happens during a rescue?

```text
Trying ──► Send GET and HEAD requests to old while it's up
             │
             └── After 10 trial visits
                   ├── 2 or more failures ──► Rest for 5 minutes
                   └── 0 or 1 failure ──────► Hold traffic on old
                                                 │
                                          Hub saves the pin
                                                 ▼
                                               Pinned
```

- During the trial, only reading is tested. Anything that saves data stays out of it.
- If old passes, everything for that feature goes to old while the router waits for the hub to save the pin.
- If old fails too, the feature gets a break before the next try.

The numbers are in the [router guide](../../docs/router.md).

## What changed

**[`3bf96e0`](https://github.com/Yengner/theseus/commit/3bf96e0)** Dec 27, +506 −5: feat: switch a broken feature back to the old version automatically

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/judge.go](../../cmd/theseus-router/judge.go) | Counts the last minute and decides if a feature looks broken |
| Added | [cmd/router/rescue.go](../../cmd/theseus-router/rescue.go) | Tries old, then holds, rests or pins |
| Added | [cmd/router/count.go](../../cmd/theseus-router/count.go) | Counts every answer, and looks for trouble |
| Added | [cmd/fakeapp/main.go](../../cmd/fakeapp/main.go) | A fake app I can break on purpose |
| Changed | [cmd/router/pins.go](../../cmd/theseus-router/pins.go) | The router can pin by itself |
| Added | [cmd/router/judge_test.go](../../cmd/theseus-router/judge_test.go) | Tests for the judge |
| Added | [cmd/router/rescue_test.go](../../cmd/theseus-router/rescue_test.go) | Tests for the rescue |

<details>
<summary>5 more files</summary>

- **Added:** [cmd/router/count_test.go](../../cmd/theseus-router/count_test.go), [decisions/notes/007-judge.md](007-judge.md)
- **Changed:** `.theseus/pins.json`, [cmd/router/main.go](../../cmd/theseus-router/main.go), [cmd/theseus/fingerprint.go](../../cmd/theseus/fingerprint.go)

</details>

**[`b10be85`](https://github.com/Yengner/theseus/commit/b10be85)** Dec 27, +1 −1: update: decreased wait time for judge by 8 seconds

| | File | What it adds |
|---|---|---|
| Changed | [cmd/router/count.go](../../cmd/theseus-router/count.go) | Looks every 2 seconds, it was 10 |

**[`8a1baf1`](https://github.com/Yengner/theseus/commit/8a1baf1)** Dec 28, +49 −7: fix: notice when a feature fails on the old version

| | File | What it adds |
|---|---|---|
| Changed | [cmd/router/report.go](../../cmd/theseus-router/report.go) | Also notices when a pinned feature fails on old, because then there's nowhere else to go |
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | Counts visits on old too |
| Changed | [internal/hub/dashboard.html](../../internal/hub/dashboard.html) | Shows it |

<details>
<summary>1 more file</summary>

- **Added:** [cmd/router/report_test.go](../../cmd/theseus-router/report_test.go)

</details>

**[`d855e8a`](https://github.com/Yengner/theseus/commit/d855e8a)** Dec 30, +18 −1: Fix: Report now checks when new is down and everyone is on old

| | File | What it adds |
|---|---|---|
| Changed | [cmd/theseus-router/report.go](../../cmd/theseus-router/report.go) | Same fix for when new is down and everyone is on old |
| Changed | [cmd/theseus-router/report_test.go](../../cmd/theseus-router/report_test.go) | Test for it |
