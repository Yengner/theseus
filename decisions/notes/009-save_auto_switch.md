# 009: What if I restart the router while the hub is down?

Dec 29, 2026. Built, the decision is [012](../012-remember-switches.md)

## The part I missed

Say reports breaks on new while the hub is down. The router tries old, reports works again, and everything looks fine. Then I restart the router.

Where does it find out that reports needs to stay on old?

It used to have no way to know. The switch was only in memory and the hub never heard about it. I'd be back on the broken page, waiting for another 20 visits before the router could even judge it again.

## Why I need two files

I could put reports in `pins.json`, but the first refresh from the hub would replace that file with the list from before the outage. No reports in it.

So I keep two lists:

| File | What's in it |
|---|---|
| `~/.theseus/deepvisor/pins.json` | The last list I got from the hub |
| `~/.theseus/deepvisor/holds.json` | What the router still needs to tell the hub |

A hold can be as small as `{"reports":"5 of 26 visits failed"}`. I keep the reason so it shows up in the dashboard history later.

## How I check it

1. Take the hub down and let reports pass its trial on old.
2. Check that reports is in `holds.json`. Restart the router from the same folder while the hub is still down.
3. The first visit to reports should go to old. I shouldn't have to break it all over again.
4. Bring the hub back. Once the pin is saved and the list refreshes, reports should be in `pins.json`, and the holds file should be `{}` if that was the only one.

The time in the history is when the hub accepted the pin. If I want to know when it really started failing, I need the router logs too.

## Things to remember

- I write a temporary file and rename it, so a restart can't pick up half a write.
- A missing file is fine on the first start. A damaged one stops it, because I can't tell which features are safe on new.
- If a write fails, the switch still works in memory. Check the log before restarting. Sending the same pin twice is safe.
- `result` and `tick` already hold the mutex when they call `save`. Locking it again inside `save` would leave the router waiting on itself.
- Pinning by hand with `theseus pin` still needs the hub.

[The tests](../../cmd/theseus-router/holds_test.go)

## What changed

The code is listed in [012](../012-remember-switches.md#what-changed). This note came first, as the plan.

**[`57bd399`](https://github.com/Yengner/theseus/commit/57bd399)** Dec 29, +53 −0: docs: plan saving automatic switches

| | File | What it adds |
|---|---|---|
| Added | [decisions/notes/009-save_auto_switch.md](009-save_auto_switch.md) | The plan, before any code |
