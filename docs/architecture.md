# How Theseus works

When I follow a request through the code, I start by asking what I'm
trying to change. Am I replacing a container, shipping a commit, or just
moving reports back to the old copy?

```text
Deploying a service

  CLI ── desired image ──► Hub ◄── heartbeat and result ── Agent
                           │  └────────── plan ──────────►  │
                         SQLite                           Docker

Shipping a commit

  CLI ──► Docker builds and starts a third copy
   └──► Hub saves the pair ──► Router confirms ──► CLI retires one copy

Serving a request

  Browser ──► Router ──┬──► new (default 3001)
                │      └──► old (default 3002)
                │
                └── sends reports to the hub and reads pins from it
```

A **service** is an app such as `shop`. A **feature** is a group of paths
inside it, such as `/reports` and `/api/reports`. A **pin** tells the router
to use the old version for one feature. The rest of the app can stay on new.

The agent replaces one container at a time. The router expects two versions
to be available separately. Running `theseus deploy` doesn't set up that pair.

## Where to start

| My question | Where I look |
|---|---|
| Which commands work locally and which call the hub? | [Command list](commands.md) |
| Can I move scoring without moving games? | [GameTime feature map](cli.md) |
| What travels over HTTP? | [API](api.md) |
| Who decides whether to deploy? | [Hub and planner](hub.md) |
| What happens when a container fails? | [Agent and Docker](agent.md) |
| Why did this page go to old? | [Router](router.md) |
| Which version should become the next backup? | [Shipping and backup selection](ship.md) |

The programs start in [cmd](../cmd). They share Go packages in
[internal](../internal). The [decision records](../decisions) explain why
the design changed over time.
