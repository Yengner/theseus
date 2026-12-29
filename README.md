# Theseus

**Roll back one broken feature without rolling back your whole app.**

Theseus runs two versions of your app side by side, new and old. When a feature
starts failing on new, it checks that the feature works on old, then sends only
that feature there. Everything else stays on new.

It works with a normal Next.js app. You don't have to split it into services.

[How it works](docs/architecture.md) · [Commands](docs/commands.md) · [Shipping](docs/ship.md)

> Theseus is an early project. It has run in front of a real Next.js app on one
> computer, but not in production.

## Try it

You need Go, a C compiler for SQLite, `curl`, and macOS or Linux. The demo uses a small stand-in
app, so you don't need your own.

```bash
git clone https://github.com/Yengner/theseus.git
cd theseus
demo/start.sh
```

In a second terminal, start some visitors:

```bash
demo/visit.sh
```

Wait about 15 seconds. Then, in a third terminal, simulate a broken reports page:

```bash
demo/break.sh
```

Reports fails for a few seconds, then comes back from the old version. Campaigns
never leaves new. The dashboard is at http://localhost:7070.

## How it works

```mermaid
flowchart TD
    V[Visitors] --> R[Router]
    R --> N[New version]
    R --> O[Old version]
    R <-->|pins and reports| H[Hub]
    C[theseus command] --> H
    H --> D[Dashboard]
```

- **Router:** every visit goes through it. It knows which feature each address
  belongs to, counts errors, and picks new or old.
- **Hub:** remembers what's on old, why, and when it changed.
- **Dashboard:** shows the commits serving traffic, feature health and which problems need a person.

If the hub goes down, the router keeps serving traffic. When a feature
passes its trial on old, the router saves the switch in `.theseus/holds.json`.
After a restart in the same directory it restores the switch and retries
until the hub saves the pin. See [router recovery](docs/router.md#recovering-a-switch).

### When it switches

A feature moves to old only when all of these are true:

1. It had at least 20 visits in the last minute.
2. About 11% or more of them failed.
3. The other features together don't also meet both thresholds.
4. At most one of ten trial visits to old failed. Only GET and HEAD requests
   take part in that trial.

Features marked shared, such as login, require a manual switch. The
dashboard tells you they need you.

## Use it on your app

Install the command from the Theseus folder:

```bash
go install ./cmd/theseus
theseus key
```

The CLI creates a private key at `~/.theseus/key` and leaves any existing
key alone. The hub, router and agent read it at startup. Anyone who can
reach the hub can read status. Changes require the key.

Then, from your Next.js project:

```bash
theseus init    # find the features and write theseus.yaml
theseus check   # make sure every address belongs to one feature
theseus map     # write the file the router reads
```

`init` reads your code to group pages with the APIs behind them. If a group
looks wrong, `theseus merge` fixes it. See [all commands](docs/commands.md).

## Ship a commit

Start the [hub and router](docs/commands.md#programs) with two app copies.
The default ports are 3001 for new and 3002 for old. Once the router is
reporting, run these from your app's Git repository, replacing `shop` with
your service name.

```bash
theseus versions shop
theseus ready shop
theseus ship shop
```

The first two commands show the pair and the backup decision. The third
builds the latest commit with Docker, checks a third copy on a free port,
and switches traffic. The router must confirm before Theseus retires a
copy. See the [shipping guide](docs/ship.md) for prerequisites and recovery.

## What it can't do yet

- It only understands Next.js apps that use the `app/` folder.
- It can't see wrong data. A page that loads with bad numbers looks healthy, so
  you switch that one yourself with `theseus pin`.
- Both versions share one database. A change that old can't read will break the
  rollback.
- It counts a visit when it ends, so it doesn't watch long live connections well.
- The router is a single program. If it goes down, so does the site.
- One key grants all changes. Keep the hub on loopback because HTTP sends the key in clear text.
- A disk write failure can leave a switch in memory only. Check the router log before restarting.


