# 013: Give each app its own first ship

**Status:** going with it

This came up when I added GameTime. Deepvisor has a login page. GameTime can be working perfectly and still fail a check on `/login`. I also don't want my first GameTime release picking up a list of Deepvisor features that broke last week.

So each app brings its own:

| What's different per app | Where I keep it |
|---|---|
| Page to check | `health` in `theseus.yaml`. The router gets the same path with `-health` |
| Values to build the image | `build` lists the names to read at build time |
| Values when the container starts | `run` lists names like `DATABASE_URL`. The values stay out of the YAML |
| Versions, pins and waiting switches | `.theseus/<service>/`, next to where the router runs |

## What counts as the first ship?

I check if the hub has a saved pair for this service. I can't ask the router, because it reports its default ports even when neither one has my app on it.

```text
No saved pair yet      A on one port  +  A on a second port
                       new                old

Next healthy release   B on a free port + A stays available
                       new                old
```

Both copies have to pass the health check before I save the first pair. So I get a spare process right away.

But if the first commit has a bug, both copies have it. I need a second release before I can really roll back code.

[Shipping steps](../docs/ship.md) · [How the router remembers a switch](012-remember-switches.md)

## What changed

**[`61afe47`](https://github.com/Yengner/theseus/commit/61afe47)** Dec 29, +143 −29: feat: ship apps with their own health page and settings

| | File | What it adds |
|---|---|---|
| Changed | [cmd/theseus/ship.go](../cmd/theseus/ship.go) | `firstShip`, starts the same commit twice |
| Changed | [internal/fingerprint/config.go](../internal/fingerprint/config.go) | `health` and `run` in theseus.yaml |
| Changed | [internal/docker/app.go](../internal/docker/app.go) | Passes the `run` values to the container |
| Changed | [cmd/router/main.go](../cmd/theseus-router/main.go) | The `-health` option, and a folder per app |
| Changed | [cmd/router/version.go](../cmd/theseus-router/version.go) | Checks that page, not always `/login` |
| Changed | [internal/routes/draft.go](../internal/routes/draft.go) | Keeps those settings when Theseus rewrites the file |
| Added | [internal/routes/write_test.go](../internal/routes/write_test.go) | Makes sure none of them get lost |
