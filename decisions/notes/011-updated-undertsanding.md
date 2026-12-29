# How the CLI, agent and router share the API

Each program creates its own client. They all import the same Go package,
so they agree on what the hub expects and what it sends back.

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

See the [API guide](../../docs/api.md) for all five files and their endpoints.
