# 009: Check new before making it the backup

**Status:** going with it

Theseus keeps two versions running. If a feature breaks on `new`, the router can send it back to `old`. So when I ship the next version, I don't want to lose the only copy where that feature still works.

Say A is `old`, B is `new`, and I'm shipping C. C becomes `new` either way. The question is who's the backup:

- B looks healthy → B becomes the backup and A goes away.
- B doesn't look healthy → I keep A.

## When I keep A

Any one of these is enough:

- The router's last report is more than 10 seconds old.
- B is down.
- A feature is pinned to A, or is still switching over to it.
- The router flagged a feature for me to look at.
- At least 11% of visits to any one feature failed.

`theseus ready` shows which version I'd keep and why. It doesn't change anything.

The "still switching" one is easy to miss. While the router is testing a broken feature on A, the hub can show zero errors and no pin yet. So the router says when a switch is happening, and I don't replace A halfway through that test.

## The bad part

If nobody visited in the last minute, I can't tell how B does with real people. I get a warning, but a quiet minute alone won't stop B from becoming the backup.

## What changed

**[`d69de2c`](https://github.com/Yengner/theseus/commit/d69de2c)** Dec 29, +207 −15: feat: decide whether new is healthy enough to become old

| | File | What it adds |
|---|---|---|
| Added | [internal/ship/ship.go](../internal/ship/ship.go) | `Decide`, which is the list above |
| Added | [internal/ship/ship_test.go](../internal/ship/ship_test.go) | Tests for it |
| Added | [cmd/theseus/ship.go](../cmd/theseus/ship.go) | `theseus ready`, prints the answer |
| Changed | [internal/api/router.go](../internal/api/router.go) | The CLI can ask the hub how the app is doing, and each feature says if it's switching |
| Changed | [cmd/router/rescue.go](../cmd/theseus-router/rescue.go) | Knows when a feature is on its way to old |
| Changed | [cmd/router/report.go](../cmd/theseus-router/report.go) | Puts that in the report |
| Changed | [cmd/theseus/main.go](../cmd/theseus/main.go) | Adds the command |

<details>
<summary>7 more files</summary>

- **Changed:** `.theseus/pins.json`, [cmd/hub/main.go](../cmd/theseus-hub/main.go), [cmd/router/main.go](../cmd/theseus-router/main.go), [cmd/router/report_test.go](../cmd/theseus-router/report_test.go), [internal/api/client.go](../internal/api/client.go), [internal/hub/key.go](../internal/hub/key.go), [internal/hub/key_test.go](../internal/hub/key_test.go)

</details>
