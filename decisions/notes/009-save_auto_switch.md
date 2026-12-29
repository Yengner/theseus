# 009: Save automatic switches before the hub does

Date: 2026-12-29
Status: accepted

## Problem

The router can move a broken feature to old while the hub is down. Previously, that
switch lived only in memory until the hub saved it.

A restart during the outage used to have three consequences.

1. The router forgot the switch.
2. People went back to the broken page.
3. The router needed at least 20 fresh visits to judge the feature again.

## Decision

Write the switch to a file as soon as the router makes it.

- File: `.theseus/holds.json`
- Contents: each feature and why it was switched, like
  `{"reports": "5 of 26 visits failed"}`

## How it works

1. Old passes the test, so the router moves the feature to old.
2. The router writes the feature to `holds.json`.
3. When the hub is reachable, the router saves the pin there.
4. After the hub confirms, the router removes the feature from `holds.json`.
5. When the router starts, it reads `holds.json` and keeps those features on old.

## Why a separate file

`pins.json` is a copy of the hub's list. When the hub comes back, its list
replaces that file, and a switch the hub never heard about would be erased.

## Rules

- Write a new file, then swap it in, so a crash can't leave half a file.
- If the file can't be written, switch anyway and log it. Helping users comes first.
- Remove a feature only after the hub confirms. Saving the same pin twice is safe.
- A missing file means there are no saved holds. A damaged file stops startup.
- The caller holds the rescue mutex while saving. Taking it again inside
  `save` would block the router.

## Tests

- Hub down, feature switches, router restarts: the feature is still on old.
- Hub comes back: the pin is in the hub, and `holds.json` is empty.
- The file can't be written: the feature still switches.

See [the recovery tests](../../cmd/router/holds_test.go) and [Decision 012](../012-remember-switches.md).

## Not fixed by this

- The hub's history shows when the hub came back, not when the switch happened.
- `theseus pin` still needs the hub.
