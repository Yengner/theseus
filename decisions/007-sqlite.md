# 007: Store the hub's data in SQLite

**Status:** Accepted for v1

## The situation
The hub kept everything in memory, so a restart forgot which versions
I wanted and which plans were open.

## What I chose
SQLite, in one file next to the hub.

## Why
- There's no database server to install or run.
- It's a local file, so there's no network delay.
- Only one hub writes to it, and it doesn't write much.

## What else I looked at
Postgres. It handles many writers over a network, but it's another
service to run, secure, and back up before I need any of that.

## The downside
- If that machine or its disk dies, the hub's data goes with it.
  I need to back up the file.
- The Go driver uses C code, which makes it harder to build the hub
  for a different kind of machine.

## What would change my mind
Needing a second hub on another machine, or enough writes that
requests start waiting for each other.