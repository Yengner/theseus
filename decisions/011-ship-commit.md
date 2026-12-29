# 011: Wait for the router before stopping a copy

**Status:** Accepted

## The situation

A and B are serving the app. I want to ship C without taking either
copy away while C builds. Even after the hub saves the change, the
router might still be sending people to A or B.

## What I chose

Start C on a free port and check its login page directly. Then ask the
router again how B is doing. The build may have taken a few minutes.

```text
A is old, B is new
        │
        ├── C fails its check ──► Remove C and leave A and B alone
        │
        └── C passes
              ├── B looks healthy ──► Keep C and B, retire A
              └── B has a problem ──► Keep C and A, retire B
```

Once I ask the hub to switch, C might already have visitors. If the
reply gets lost, I leave all three running. I only stop the spare copy
after the router confirms the pair, five seconds pass, and the router
still reports that pair. The container must match the service and port.

## Why

A lost reply looks the same whether the hub saved the change or failed
before saving it. Removing C on a guess could take down the live app.

## The downside

I need room for three copies during a release. An interrupted switch
can leave a spare container to check by hand. Five seconds gives short
requests time to finish, but a long request may still be running.

See the [backup rule](009-ship.md), [port swap](010-swap-versions.md)
and [shipping guide](../docs/ship.md).
