# Commands I use while testing

[Set up](#set-up) · [Run and ship](#run-and-ship) · [Fix](#fix) · [Look](#look)

In GameTime I type `theseus pins`. From the Theseus repo I type
`theseus pins gametime`. Both ask the same hub. The short form reads
`app` from the project's `theseus.yaml` and lowercases it. An explicit
name wins. Both `theseus` and `theseus help` print grouped help.

## Set up

From the Theseus repo I run `go install ./cmd/...` to install the CLI
and its helpers together. Then I switch to the app repo. Theseus scans
the last commit, so I commit new pages first.

| Command | When I use it |
|---|---|
| `theseus init` | Draft the first `theseus.yaml`. It leaves an existing file alone. |
| `theseus update` | Add uncovered pages and drop missing entries after a commit. |
| `theseus split scoring '/games/[id]/scoring'` | Give the scoring folder [its own switch](cli.md). |
| `theseus merge <into> <from>...` | Join groups or rename a feature. |
| `theseus share <feature>` | Require a person to switch this feature. |
| `theseus unshare <feature>` | Allow automatic switches again. |
| `theseus check` | Find missing owners, tied entries and paths that disappeared. |
| `theseus routes` | See which feature owns each address. |

Commands that rewrite the YAML can drop my comments. I check
`git diff -- theseus.yaml` afterward. When the routes change, I restart
`theseus start` so the router gets a fresh map.

## Run and ship

```bash
# Terminal 1, from the app repo
theseus start

# Terminal 2, same repo
theseus versions
theseus pins
theseus ready
```

I open the app URL printed in terminal 1. The router takes the first
free port from 8090 through 8099. If the window says it also runs the
hub, Ctrl+C stops both. Other routers can keep serving, but they lose
the hub until I bring it back. A router that reused a hub leaves it alone.

| Command | What happens |
|---|---|
| `theseus start` | Checks routes, creates the key if missing, writes a map, starts or reuses the hub and runs the router. |
| `theseus ready` | Explains the backup decision. Nothing moves. |
| `theseus build` | Builds the last commit locally. Traffic stays put. |
| `theseus ship` | Builds the last commit and changes traffic. I check [the backup first](ship.md). |

Starting the router doesn't start the app containers. On a fresh app
I use [the first ship](ship.md#first-ship) to create the pair.

I can list build and runtime settings separately in `theseus.yaml`.
Build values can end up in the image. I keep secrets out of that list.

```yaml
build:
  env_file: ".env.local"
  args: [NEXT_PUBLIC_API_URL]
run:
  env_file: ".env.run"
  args: [DATABASE_URL]
```

### What I want GitHub to confirm

In GameTime I added this to `theseus.yaml`. I use the job name I see
on GitHub and sign in with `gh auth login` on my Mac.

```yaml
ship:
  branch: "main"
  check: "check"
```

When I run `theseus ship`, Theseus asks whether the commit is on
GitHub's `main` and whether the named check passed on that commit.
It gives the check a minute to appear and up to 15 minutes to finish.
If GitHub can't answer or the check fails, the build doesn't start.
A commit I make while waiting stays out of this release.

Both settings go together. Leaving out the whole rule keeps the older
behavior with a warning. I can still use `pin` and `use` during a GitHub
outage. Switching versions won't undo a database change.

## Fix

A wrong score with a 200 response looks healthy to the router. That's
when I pin scoring myself. The hub records the reason.

| Command | What changes |
|---|---|
| `theseus pin scoring "wrong total"` | Send scoring to old. Leave the rest of the game alone. |
| `theseus unpin scoring "verified the fix"` | Remove the pin after checking the fix on new. |
| `theseus use <new> <old>` | Assign two running copies by hand. Each argument looks like `8a1baf1d02c3@3003`. |

Manual pins need the hub. During an outage the router keeps pending
automatic switches in [its own files](router.md#recovering-a-switch).

## Look

| My question | Command |
|---|---|
| Which pair did the hub save? | `theseus versions` |
| Which pins has the hub confirmed? | `theseus pins` |
| Which features changed in my last commit? | `theseus changed HEAD~1 HEAD` |
| What fingerprint did each feature get? | `theseus fingerprint [commit]` |
| What image and plans did the agent report? | `theseus status` |

I compare the saved pair with the [GameTime dashboard](http://127.0.0.1:7070/apps/gametime)
to see what the router last reported. A package update can still change
behavior without changing a fingerprint.

## Programs

I use these when I want to run the pieces separately from the Theseus repo.

| Command | Why I'd run it |
|---|---|
| `theseus key` | Create the key before starting the hub manually. |
| `theseus map` | Write `theseus.map.json` in the app repo for a manual router. |
| `theseus-hub -db "$HOME/.theseus/hub.db"` | Keep the hub in its own terminal while I restart routers. |
| `theseus-router -service gametime -map /path/to/theseus.map.json -health / -state "$HOME/.theseus" -addr 127.0.0.1:8091` | Choose the router address and state folder myself. |
| `go run ./cmd/agent` | Run the [single-container agent](agent.md). |
| `theseus deploy <service> <image>` | Ask the agent to replace one container. This command still needs the service name. |
| `go run ./cmd/fakeapp -port 3001 -break /reports` | Run a stand-in with broken reports. |

`THESEUS_HUB` points the CLI and router at an existing hub. Automatic
startup uses the default `http://127.0.0.1:7070`. `THESEUS_KEY_FILE`
overrides the key path. Start keeps the database and app folders beside
that key, normally in `~/.theseus/`.
