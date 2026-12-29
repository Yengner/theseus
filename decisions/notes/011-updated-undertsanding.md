# How the CLI, agent and router share the API

When I see `api.NewClient` in three different programs, it helps to draw
where the clients live. Each program gets its own client in memory.
What they share is the Go code that describes the messages.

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

For example, the router builds a report and calls `SendRouterReport`.
The hub reads that report and saves it. The CLI can ask the hub for
information without opening the database itself.

See the [API guide](../../docs/api.md) when I need to find the method behind an endpoint.
