# Commands

Run `theseus help` to see the list for your version.

Inside an app's folder you can leave out `<service>`. Anywhere else, name the app:
`theseus pins deepvisor`.

## Start

| Command | What it does |
|---|---|
| `theseus start` | Runs this app's router, and the hub if it isn't running yet. Ctrl+C stops both |

The first app gets port 8090, the next one 8091. Everything Theseus saves is in
`~/.theseus`. If you add or move a page, commit it and start again.

## Set up an app

Run these inside your app's folder. They read your last commit, so commit first.

| Command | What it does |
|---|---|
| `theseus init` | Finds the features and writes `theseus.yaml`. It never replaces an existing file |
| `theseus routes` | Lists every address and its feature |
| `theseus check` | Fails if an address is missing, counted twice, or a listed path doesn't exist |
| `theseus update` | Adds new pages to `theseus.yaml` and drops deleted ones |
| `theseus split <name> <address>` | Gives one page its own feature |
| `theseus merge <into> <from>...` | Joins features, or renames one |
| `theseus share <feature>` | Only a person can switch it |
| `theseus unshare <feature>` | Theseus can switch it |
| `theseus map` | Writes `theseus.map.json`, if you run the router yourself. `start` does this for you |

`update`, `split`, `merge`, `share`, and `unshare` rewrite `theseus.yaml`, so comments you added by
hand are lost.

After you add or move a page, run `theseus update`.

## See what changed

Run these inside your app's folder.

| Command | What it does |
|---|---|
| `theseus changed <old> [new]` | Shows which features changed between two commits |
| `theseus lane [base]` | Shows how much testing your last commit needs, and why. It compares with `origin/main` unless you name another base. A commit message can ask for more with a line like `Lane: careful, because it deletes data` |
| `theseus visit <port>` | Opens every page on one running copy, and fails if one is broken or has no example to try |
| `theseus fingerprint [commit]` | Shows a code for each feature. The same code means the same files |

These don't look at package updates, so "same" isn't a promise if you changed
`package.json`.

## Ship

The hub and router have to be running. Run `ship` and `build` inside your app's
folder.

| Command | What it does |
|---|---|
| `theseus key` | Makes the secret key in `~/.theseus/key`. It never replaces or prints it |
| `theseus ship <service>` | Builds the last commit and puts it in front of users |
| `theseus build` | Only builds the image |
| `theseus ready <service>` | Shows whether today's new is healthy enough to become old |
| `theseus versions <service>` | Shows which copy is new and which is old |
| `theseus use <service> <new> <old>` | Switches copies by hand, each like `8a1baf1d02c3@3003` |

If your build needs settings, list them in `theseus.yaml`. They end up inside the
image, so never list a secret:

```yaml
build:
  env_file: ".env.local"
  args:
    - NEXT_PUBLIC_API_URL
```

To only ship commits that are merged and passed on GitHub, add this. It needs GitHub's
`gh` program, signed in:

```yaml
ship:
  branch: "main"
  check: "check"
```

These rules come from `theseus.yaml` on GitHub's main branch, not from your copy. A branch that
changes them still has to follow the old ones until it's merged.

`ship` waits up to 15 minutes for the check. If GitHub doesn't answer, it refuses. `pin`
and `use` never ask GitHub, so you can still go back to the old version.

`theseus ship --unchecked "why"` ships without asking GitHub at all. Everything else still
happens, and the Runs page shows your reason.

Before anyone sees a release, `ship` opens every page on the new copy. A page like
`/games/[id]` needs a real example:

```yaml
features:
  games:
    entry:
      - "src/app/games/"
    try:
      - "/games/2025_22_SEA_NE"
```

If a page is broken, or fails for people today too so nobody can tell, it doesn't ship.

Then 5% of visitors get the new copy, then 25%, then 50%. `ship` stops and sends everyone
back if a feature does clearly worse there than for everyone else. If `ship` itself dies, they
go back within about 15 seconds.

`theseus ship --despite "why"` ships when something outside is down, so nobody can tell if the
release works. It can't push through a page that the release broke.

Every ship is saved. See them all, with their output, at
`http://localhost:7070/apps/<service>/runs`. The values under `run:` in
`theseus.yaml` are hidden from the saved output.

After a good ship, Theseus deletes the app's old images. It keeps the two that are running, and
Docker keeps any that a container still uses.

Theseus only stops containers it started. `ship` doesn't undo database changes.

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

A pin stays until you remove it.

## Run one container with the agent

| Command | What it does |
|---|---|
| `theseus deploy <service> <image>` | Sets the image that should run |
| `theseus status <service>` | Shows what's wanted, what's running, and recent changes |

## Programs

`theseus start` runs the first two for you. Run these from the Theseus folder.

| Command | What it does |
|---|---|
| `go run ./cmd/theseus-hub` | Starts the hub and dashboard on port 7070 |
| `go run ./cmd/theseus-router -service <name> -map <file>` | Starts the router on port 8090 |
| `go run ./cmd/agent` | Starts the agent |
| `go run ./cmd/fakeapp -port 3001 -break /reports` | Starts a stand-in app you can break |

Until the first `ship`, the router expects new on port 3001 and old on port 3002.

## Settings

| Name | What it does |
|---|---|
| `THESEUS_HUB` | Uses a hub other than `http://127.0.0.1:7070` |
| `THESEUS_KEY_FILE` | Uses a key file other than `~/.theseus/key` |
