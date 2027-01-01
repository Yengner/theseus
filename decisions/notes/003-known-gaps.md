# 003: Known gaps

## What if the agent crashes right after a rollback?

- [ ] Still open

A is running again, but the hub never got the result. When the agent checks back in, it can get handed the same bad plan again.

If only the hub is down, it's fine. The agent keeps resending the result until the hub answers. But that result is only in memory, so a crash loses it.

Before I rely on this, I want to save the result to disk, and test a restart between putting A back and telling the hub.

## What changed

**[`cc9ec4d`](https://github.com/Yengner/theseus/commit/cc9ec4d)** Dec 22, +281 −17: client, loop: agent loops through server to listen to called by the hub, client connects the gateway between hub and agent

| | File | What it adds |
|---|---|---|
| Added | [internal/agent/loop.go](../../internal/agent/loop.go) | The agent keeps checking in, runs plans one at a time and resends results |
| Added | [internal/agent/loop_test.go](../../internal/agent/loop_test.go) | A lost report gets resent, and a dead hub leaves the service alone |
| Added | [internal/api/client.go](../../internal/api/client.go) | How the agent talks to the hub |
| Changed | [cmd/agent/main.go](../../cmd/agent/main.go) | Runs the loop instead of quitting after one plan |
| Added | [decisions/notes/002-SQLite.md](002-SQLite.md) | What a hub restart breaks |
| Added | [decisions/notes/003-known-gaps.md](003-known-gaps.md) | This note |
