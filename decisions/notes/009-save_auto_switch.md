# 009: Save automatic switches before the hub does

Date: 2026-12-29
Status: planned, not built yet

## Problem

The router can move a broken feature to old while the hub is down. Until the hub
saves that switch, it exists only in the router's memory.

If the router restarts before the hub comes back:

1. The router forgets the switch.
2. People go back to the broken page.
3. The router has to see about 20 failed visits before it switches again.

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

## Tests

- Hub down, feature switches, router restarts: the feature is still on old.
- Hub comes back: the pin is in the hub, and `holds.json` is empty.
- The file can't be written: the feature still switches.

## Not fixed by this

- The hub's history shows when the hub came back, not when the switch happened.
- `theseus pin` still needs the hub.