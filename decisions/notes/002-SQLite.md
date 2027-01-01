# 002: What does a hub restart break?

- **Prediction:** a hub restart rolls services back.
- **What happened:** plans and desired versions are lost, but the services keep running.

**Rule:** ask which part actually takes the action. The hub only decides. The agent is the one touching containers.

That's why the hub saves to SQLite now, see [007](../007-sqlite.md).

## What changed

**[`1b7cfe5`](https://github.com/Yengner/theseus/commit/1b7cfe5)** Dec 22, +292 −118: hub: save desired versions and plans in SQLite *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/hub/store.go](../../internal/hub/store.go) | The database, so a restart doesn't forget |

**[`cc9ec4d`](https://github.com/Yengner/theseus/commit/cc9ec4d)** Dec 22, +281 −17: client, loop: agent loops through server to listen to called by the hub, client connects the gateway between hub and agent *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [decisions/notes/002-SQLite.md](002-SQLite.md) | This note |
