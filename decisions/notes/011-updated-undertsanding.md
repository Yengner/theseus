# 011: How the CLI, agent and router share the API

When I see `api.NewClient` in three different programs, it helps to draw where the clients live. Each program has its own client in memory. What they share is the Go code that says what the messages look like.

```text
CLI                Agent              Router
 │                   │                   │
api.Client        api.Client          api.Client
 │                   │                   │
 └───────────────────┼───────────────────┘
                     │ HTTP and JSON
                     ▼
                    Hub
                     │
                     ▼
                   SQLite
```

So the router builds a report and calls `SendRouterReport`. The hub reads it and saves it. The CLI can ask the hub for things without ever opening the database itself.

When I need to find which method goes with which address, it's in the [API guide](../../docs/api.md).

## What changed

**[`4fa6a2b`](https://github.com/Yengner/theseus/commit/4fa6a2b)** Dec 21, +204 −1: hub: serve desired state, heartbeats, and results over HTTP

| | File | What it adds |
|---|---|---|
| Added | [internal/api/api.go](../../internal/api/api.go) | The messages the hub and agent send each other |
| Added | [internal/hub/http.go](../../internal/hub/http.go) | The hub answers over HTTP |
| Added | [cmd/hub/main.go](../../cmd/theseus-hub/main.go) | Runs the hub |
| Changed | [internal/hub/hub.go](../../internal/hub/hub.go) | Moves one error so the HTTP side can use it |
| Added | [internal/hub/http_test.go](../../internal/hub/http_test.go) | A full deploy over HTTP |

**[`24d0b5c`](https://github.com/Yengner/theseus/commit/24d0b5c)** Dec 29, +448 −80: docs: document system architecture and component workflows, add ship decision and improve diagrams

| | File | What it adds |
|---|---|---|
| Added | [docs/architecture.md](../../docs/architecture.md) | How it all fits together |
| Added | [docs/api.md](../../docs/api.md) | The API guide |
| Added | [docs/hub.md](../../docs/hub.md) | The hub |
| Added | [docs/agent.md](../../docs/agent.md) | The agent |
| Added | [docs/router.md](../../docs/router.md) | The router |
| Added | [docs/ship.md](../../docs/ship.md) | Shipping |
| Added | [docs/cli.md](../../docs/cli.md) | The CLI |
| Added | [decisions/009-ship.md](../009-ship.md) | The backup rule |
| Added | [decisions/notes/011-updated-undertsanding.md](011-updated-undertsanding.md) | This note |

<details>
<summary>4 more files</summary>

- **Changed:** [decisions/001-language.md](../001-language.md), [decisions/notes/005-router-flow.md](005-router-flow.md), [decisions/notes/006-pins.md](006-pins.md), [decisions/notes/007-judge.md](007-judge.md)

</details>
