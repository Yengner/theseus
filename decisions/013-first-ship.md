# 013: Give each app its own first ship

**Status** Accepted

## What changed when I added GameTime

Deepvisor has a login page. GameTime can be working perfectly and still
fail a check against `/login`. I also don't want my first GameTime release
picking up a list of Deepvisor features that broke last week.

## What I chose

| What varies by app | Where I keep it |
|---|---|
| Page to check | `health` in `theseus.yaml`. I pass the same path to the router with `-health`. |
| Values needed to build the image | `build` lists the names to read at build time. |
| Values needed when the container starts | `run` lists names like `DATABASE_URL`. I keep the values out of the YAML. |
| Versions, pins and pending switches | `.theseus/<service>/` under the router's working directory. |

## What counts as the first ship?

I check whether the hub has saved a pair for this service. The router
can report its default ports even when neither has my app on it.

```text
No saved pair yet      A on one port  +  A on a second port
                       new                old

Next healthy release   B on a free port + A stays available
                       new                old
```

Both copies have to pass the health check before I save the first pair.
That gives me a spare process right away. If the first commit has a bug,
both copies have it. I need a second release before I can roll back code.

[Shipping steps](../docs/ship.md) · [How the router remembers a switch](012-remember-switches.md)
