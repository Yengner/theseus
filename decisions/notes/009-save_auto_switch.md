# 009: What if I restart the router while the hub is down?

Date: 2026-12-29

Status: accepted

## The part I missed

Say reports breaks on new while the hub is down. The router tries old,
reports works again, and everything looks fine. Then I restart the router.

Where does it find out that reports needs to stay on old?

It used to have no way to know. The switch lived in memory and the hub
had never heard about it. I'd be back on the broken page waiting for
another 20 visits before the router could even judge it again.

## Why I need two files

I could put reports in `pins.json`, but the first refresh from the hub
would replace that file. The hub would send exactly the list it had
before the outage, with reports missing.

So I keep the two lists separate.

- `~/.theseus/deepvisor/pins.json` is the last list I got from the hub.
- `~/.theseus/deepvisor/holds.json` is what the router still needs to tell the hub.

A hold can be as small as `{"reports":"5 of 26 visits failed"}`. I keep
the reason so it turns up in the dashboard history after the retry.

## How I check it

1. Take the hub down and let reports pass its trial on old.
2. Check that reports is in `holds.json`. Restart the router from the
   same directory while the hub is still down.
3. The first visit to reports should go to old. I shouldn't need to
   trigger the failure all over again.
4. Bring the hub back. Once the pin is saved and the list refreshes,
   reports should be in `pins.json` and the holds file should contain
   `{}` if that was the only hold.

The time in history is when the hub accepted the pin. If I'm trying to
work out when the failure started, I need the router logs too.

## Details I want to remember

- I write a temporary file and rename it so a restart can't pick up half
  a write. A missing file is fine on first startup. A damaged file stops
  startup because I can't tell which features are safe on new.
- If a write fails, the switch still works in memory. I check the log
  before restarting. Sending the same pin twice is safe.
- `result` and `tick` already hold the mutex when they call `save`.
  Locking it again inside `save` would leave the router waiting on itself.
- Manual `theseus pin` still needs the hub.

[Recovery tests](../../cmd/theseus-router/holds_test.go) · [Decision 012](../012-remember-switches.md)
