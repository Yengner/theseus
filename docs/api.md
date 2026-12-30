# How programs talk to the hub

[Architecture](architecture.md) · [API package](../internal/api) · [Hub endpoints](../internal/hub/http.go)

The CLI, agent and router each create their own `api.Client`. They share
Go definitions so both ends agree on the JSON. Only the hub listens for
these API requests.

```text
Router builds a RouterReport
  │
  └─► SendRouterReport ─► send ─► PUT /v1/services/shop/router
                                             │
                                   Hub decodes the JSON
                                             │
                                   Saves the latest report
                                             │
Router receives 204 No Content ◄─────────────┘
```

## Where to look

| File | What it does |
|---|---|
| [api.go](../internal/api/api.go) | Defines Desired, Heartbeat, HeartbeatReply, Plan and Result. A nil plan means there's no work. |
| [client.go](../internal/api/client.go) | Builds the client. Its send method encodes a supplied body as JSON, sets headers and executes the request. |
| [pins.go](../internal/api/pins.go) | Sends a PinChange or reads a PinList. |
| [versions.go](../internal/api/versions.go) | Reads and saves the commit and port for each role. |
| [router.go](../internal/api/router.go) | Groups FeatureReport entries into a RouterReport and sends it to the hub. |
| [status.go](../internal/api/status.go) | Describes ServiceStatus and its PlanRecord history. A nil LastSeen means the agent hasn't checked in. |

All five files belong to package `api`. That's why a method in pins.go can
call the same private `send` method as a method in router.go.

## Requests for one service

Each path below starts with `/v1/services/{service}`. For example,
`GET /v1/services/shop` reads the status of shop.

| Method | Suffix | Caller and purpose |
|---|---|---|
| PUT | `/desired` | CLI calls Deploy to request an image. |
| POST | `/heartbeat` | Agent calls Heartbeat and gets an optional plan. |
| POST | `/plans/{id}/result` | Agent calls Report to finish a plan. |
| GET | None | CLI calls Status to read deployment history. |
| GET | `/pins` | CLI and router call Pins to list overrides. |
| PUT | `/pins` | CLI or router calls ChangePin to update one feature. |
| PUT | `/router` | Router calls SendRouterReport. |
| GET | `/router` | Reads the latest router report. |
| GET | `/versions` | CLI and router read the pair saved by the hub. |
| PUT | `/versions` | CLI calls SetVersions to save both roles together. |
| GET | `/overview` | Dashboard or ready reads the report, its age and pin details. |

## Which ports are taken across all apps?

`GET /v1/ports` returns both saved ports for every service, including
stopped copies. [Client.Ports](../internal/api/versions.go) reads this list
before ship chooses a port. A repeated number can reveal an older conflict.

## Access

The hub allows GET and HEAD without a key. Other methods require the
bearer key. [The key package](../internal/key) reads `~/.theseus/key`
unless `THESEUS_KEY_FILE` overrides the path. Keep plain HTTP on loopback
because it carries the key in the request. See the [key decision](../decisions/notes/010-secret-key.md).
