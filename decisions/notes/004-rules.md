# 004: Three things I keep mixing up

When I look at a service and see two different versions, I need to ask which question each one is answering.

| Question | Example after a rollback |
|---|---|
| What did I ask for? | I asked for B |
| What's running? | The agent last saw A |
| What happened? | B failed its health check and the agent put A back |

If I only look at the first two rows, it seems obvious that I should deploy B. The third row tells me I'd be trying the same broken image again. That's how a display choice can turn into a deploy loop.

Now after a failed deploy, the hub goes back to wanting the old version, so it doesn't keep retrying B.

Same thing when [switching the router](../../docs/hub.md). The hub can save a pair before the router starts using it.

## What changed

**[`1a66761`](https://github.com/Yengner/theseus/commit/1a66761)** Dec 22, +342 −12: hub: keep the old version after a failed deploy

| | File | What it adds |
|---|---|---|
| Changed | [internal/hub/hub.go](../../internal/hub/hub.go) | After a failed deploy it wants the old version again |
| Added | [internal/hub/status.go](../../internal/hub/status.go) | Saves the agent's last check-in, and answers all three questions |
| Added | [internal/api/status.go](../../internal/api/status.go) | What that answer looks like |
| Added | [cmd/mini/main.go](../../cmd/theseus/main.go) | The first CLI, with `deploy` and `status` |
| Changed | [internal/api/client.go](../../internal/api/client.go) | The CLI's side of both |
| Changed | [internal/hub/http.go](../../internal/hub/http.go) | The address for status |
| Changed | [internal/hub/store.go](../../internal/hub/store.go) | A table for the last check-in |
| Added | [internal/hub/status_test.go](../../internal/hub/status_test.go) | Tests for status |
| Changed | [internal/hub/hub_test.go](../../internal/hub/hub_test.go) | A failed deploy keeps the old version |
| Added | [decisions/007-sqlite.md](../007-sqlite.md) | The SQLite decision |
