# Commands I use while testing

If a command here doesn't work, I run `theseus` by itself to see what I
actually installed. When I've changed the CLI, I often just need to
rebuild it from the Theseus repo.

## First run

I run `go install ./cmd/theseus` from the Theseus repo, then `theseus key`
before starting the hub, router or agent.
It creates `~/.theseus/key` without printing or replacing the secret.

## Set up an app

I run these from Deepvisor. I commit new pages first so the scan can see them.

| Command | What it does |
|---|---|
| `theseus init` | Finds the features and writes `theseus.yaml`. It never replaces an existing file |
| `theseus routes` | Lists every address and its feature |
| `theseus check` | Fails if an address is missing, counted twice, or a listed path doesn't exist |
| `theseus merge <into> <from>...` | Joins features, or renames one |
| `theseus share <feature>` | Only a person can switch it |
| `theseus unshare <feature>` | Theseus can switch it |
| `theseus map` | Runs `check`, then writes `theseus.map.json` for the router |

`merge`, `share`, and `unshare` rewrite `theseus.yaml`, so I lose any comments
I added by hand.

After I add or move a page, I run `theseus check` and `theseus map` again.

## See what changed

I run these from the app repo when I'm trying to figure out why two features changed together.

| Command | What it does |
|---|---|
| `theseus changed <old> [new]` | Shows which features changed between two commits |
| `theseus fingerprint [commit]` | Shows a code for each feature. The same code means the same files |

These don't look at package updates, so "same" isn't a promise if I changed
`package.json`.

## Build and ship

Run build and ship from the app repository. Use the same service name as
the router. See [shipping](ship.md) before changing live traffic.

| Command | What it does |
|---|---|
| `theseus build` | Builds the latest commit without switching traffic. |
| `theseus versions <service>` | Shows the pair saved in the hub. |
| `theseus ready <service>` | Explains which backup the current report supports. |
| `theseus use <service> <new> <old>` | Assigns two running copies manually, each written as `commit@port`. |
| `theseus ship <service>` | Builds, checks and switches to the latest commit. |

## Switch features

The hub has to be running. A reason is required, and it's saved in the history.

| Command | What it does |
|---|---|
| `theseus pin <service> <feature> <reason>` | Sends a feature to the old version |
| `theseus unpin <service> <feature> <reason>` | Sends it back to the new version |
| `theseus pins <service>` | Lists what's on the old version |

```bash
theseus pin deepvisor reports "wrong totals"
theseus unpin deepvisor reports "fixed the totals"
```

A pin stays until I remove it. The hub lists confirmed pins only.
During an outage the router saves pending automatic switches in
`.theseus/holds.json` and retries them when the hub comes back.

## Run one container with the agent

| Command | What it does |
|---|---|
| `theseus deploy <service> <image>` | Sets the image that should run |
| `theseus status <service>` | Shows what's wanted, what's running, and recent changes |

## Programs

Run these from the Theseus folder.

| Command | What it does |
|---|---|
| `go run ./cmd/hub` | Starts the hub and dashboard on port 7070 |
| `go run ./cmd/router -service <name> -map <file>` | Starts the router on port 8090 |
| `go run ./cmd/agent` | Starts the agent |
| `go run ./cmd/fakeapp -port 3001 -break /reports` | Starts a stand-in app with broken reports |

The default ports are 3001 for new and 3002 for old. The router follows
the pair saved in the hub. Restart from the same working directory to
reuse the saved [router state](router.md#recovering-a-switch). Use a separate
working directory per router. Visit `http://127.0.0.1:7070/apps/<service>`
to see the commits in the latest router report.

## Settings

| Name | What it does |
|---|---|
| `THESEUS_HUB` | Points the CLI at a hub other than `http://127.0.0.1:7070` |
| `THESEUS_KEY_FILE` | Overrides the key path for the CLI, hub, agent and router. |
