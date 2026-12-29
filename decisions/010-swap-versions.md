# 010: Move the names instead of restarting the apps

**Status:** Accepted

## The situation

I want to try C while A and B are still serving traffic. If new always
has to run on port 3001, I have to stop B to free that port.

## What I chose

Start C on a free port first. Once it works, tell the hub which two
copies the router should use. Each copy keeps its own port.

| Copy | Port | Before | After |
|---|---|---|---|
| A | 3002 | old | Still running, outside the pair |
| B | 3001 | new | old |
| C | 3003 | Warming up | new |

This example assumes B passed the [backup check](009-ship.md). If we
still need A, I can choose C as new and keep A as old.

## Why

The hub saves both names together. The router changes where it sends
the next request. A request already on its way to B can finish there.

## The downside

The hub can accept a change before the router sees it. I check the
router's report and let existing requests finish before stopping a copy.
I also have to check the apps myself. A valid port can still be empty.

See [how to switch copies](../docs/ship.md).
