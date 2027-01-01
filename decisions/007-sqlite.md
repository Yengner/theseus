# 007: Save the hub's data in SQLite

**Status:** going with it for v1

The hub kept everything in memory. So a restart forgot which versions I wanted and which plans were open.

Now it's SQLite, one file next to the hub.

## Why

- No database server to install or run.
- It's a local file, so no network delay.
- Only one hub writes to it, and it doesn't write much.

I looked at Postgres too. It's good when a lot of things write over a network, but it's another service to run, secure and back up before I need any of that.

## The bad part

- If that machine or its disk dies, the hub's data goes with it. I need to back up the file.
- The Go driver uses C code, so building the hub for a different kind of machine is harder.

What would change my mind is needing a second hub on another machine, or so many writes that they start waiting for each other.

What I got wrong before this is in [note 002](notes/002-SQLite.md).

## What changed

**[`1b7cfe5`](https://github.com/Yengner/theseus/commit/1b7cfe5)** Dec 22, +292 −118: hub: save desired versions and plans in SQLite

| | File | What it adds |
|---|---|---|
| Added | [internal/hub/store.go](../internal/hub/store.go) | Opens the database file and makes the tables. `inTx` saves every change or none of them |
| Changed | [internal/hub/hub.go](../internal/hub/hub.go) | Reads and writes SQLite, the in-memory version is gone |
| Changed | [internal/hub/http.go](../internal/hub/http.go) | Real errors go to the log, the caller only hears that something broke |
| Changed | [internal/hub/hub_test.go](../internal/hub/hub_test.go) | Has `TestHubRemembersAfterARestart` |
| Changed | [internal/hub/http_test.go](../internal/hub/http_test.go) | Follows the new hub |
| Changed | [cmd/hub/main.go](../cmd/theseus-hub/main.go) | Opens the database when it starts |
| Changed | [go.mod](../go.mod) | The SQLite driver |
| Added | [go.sum](../go.sum) | Same |
