# 001: Upgrading a real container

What I wrote down before I tried it, and what really happened.

| Before | |
|---|---|
| Problem | Replace nginx 1.27 with 1.28, and recover if it breaks |
| Must never happen | The service is left down |
| My guess | Stop the old one, start the new one |
| What could break | Bad image, failed health check |
| Prediction | Works, since the unit tests pass |

| After | |
|---|---|
| What happened | Name conflict, and the rollback failed too |
| Why I was wrong | I thought stopping a container frees its name |

**Rule for next time:** test against the real thing early.

The fix is [005](../005-unique-containers.md).

## What changed

**[`8719ca5`](https://github.com/Yengner/theseus/commit/8719ca5)** Dec 21, +193 −0: docker: run services in uniquely named, labeled containers *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/docker/runtime.go](../../internal/docker/runtime.go) | The fix, a new name every time |

**[`abf0ba1`](https://github.com/Yengner/theseus/commit/abf0ba1)** Dec 21, +230 −3: hub: hand out plans and record results in mem *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [decisions/notes/001-upgrade-container.md](001-upgrade-container.md) | This note |
