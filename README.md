# Theseus

If I ship a change to Deepvisor and reports breaks, why should I have to
roll back campaigns too?

That's the question I'm working through with Theseus. I keep two copies
of the app running and put a Go router in front of them. If reports starts
failing, the router tries a few reads on the old copy. If they work, the
reports page and its API move back together. Campaigns stays on new.

I'm testing this locally. The part I most want to get right is what happens
when something else breaks halfway through a switch.

GameTime gives me a second way to test that idea. Scoring lives inside
games, so I want to see whether I can move just the scoring page back
without touching the rest of the game.

## Where I pick up

| What I'm doing | Where I look |
|---|---|
| Getting my bearings | [How the pieces fit](docs/architecture.md) |
| Checking what the router is actually using | [Deepvisor dashboard](http://127.0.0.1:7070/apps/deepvisor) |
| Checking scoring in GameTime | [Feature split](docs/cli.md) · [GameTime dashboard](http://127.0.0.1:7070/apps/gametime) |
| Trying to remember a flag | [Set up, ship, fix, look](docs/commands.md) |
| Thinking through what typing `theseus` should show me | [My menu sketch](decisions/notes/012-cli.md) |
| Getting ready to ship | [Shipping and recovery](docs/ship.md) |
| Remembering why I did something | [Decisions](decisions/) and [working notes](decisions/notes/) |

## The quick test I can break

From the Theseus repo, I use the demo to break reports on purpose. It
runs a stand-in app and needs ports 7070, 8090, 3001 and 3002 free.
I leave the first two terminals running.

```bash
# Terminal 1
demo/start.sh

# Terminal 2
demo/visit.sh

# Terminal 3, after about 15 seconds of visits
demo/break.sh
```

I watch the second terminal. The important part is **which copy answered**.
A 200 from both pages could also mean the whole app fell back to old.

```text
              Before       While reports fails       After the switch
/reports      200 new      500 new                   200 old
/campaigns    200 new      200 new                   200 new
```

If I get a different result, I start with the [router rules](docs/router.md).
If a port is busy and I can't find the terminal, I check the process
directly. For example, `lsof -nP -iTCP:7070 -sTCP:LISTEN` tells me who
has the hub port.

## Starting GameTime or Deepvisor

From this repo I run `go test ./...` and `go install ./cmd/...`.
That installs the CLI, `theseus-hub` and `theseus-router` together.

In the app repo I run `theseus init` once if there's no config yet.
After that my usual setup is two terminals.

```bash
# Terminal 1, in the app repo
theseus start
```

I open the address it prints. The first free router port is usually 8090.
A second app gets its own port and reuses the hub. I keep the window
that started the hub open while I work on either app.

```text
GameTime  ───► its router ───► game or scoring on new / old
                    │
               shared hub ───► dashboard for each app
                    │
Deepvisor ───► its router ───► campaigns or reports on new / old
```

`start` creates the key if needed, checks my routes and builds the map.
It passes the health path from each app's config. GameTime uses `/`
and Deepvisor uses `/login`. My state now lives in `~/.theseus/`.
[Moving an older setup](docs/hub.md#moving-an-older-setup).

## Before I ship

```bash
# Terminal 2, in the same app repo
git status --short
git log -1 --oneline
theseus versions
theseus pins
theseus ready
```

The hub tells me which pair it saved. The dashboard shows what the router
last reported. If they disagree, I want to know why before I switch.
From another repo I can still ask for `theseus versions gametime` by name.

With Docker running, `theseus ship` builds my last commit and changes
traffic. A fix that's only in my working tree won't be in the image.
On the [first ship](docs/ship.md#first-ship), both copies use the same commit.
Later ships keep the previous new copy as backup if it passes the checks.

Afterward I open the page myself. The router catches a 500, but a 200
with the wrong score still looks healthy. That's when I might run
`theseus pin scoring "wrong total"` from GameTime.

## Things I still have to account for

- Both copies use the same database. Can old still read what new writes?
- The router counts completed requests. A long-lived connection can hide
  trouble, and the router itself is still a single point of failure.
- A hub outage and a router restart are different problems. I wrote down
  [what has to survive both](decisions/notes/009-save_auto_switch.md).
- The route scanner understands the Next.js App Router. My notes on
  splitting scoring out of games are in [the CLI guide](docs/cli.md).
- I keep the hub on loopback. Reads are open and one key authorizes all
  changes. [Why I keep the key in a file](decisions/notes/010-secret-key.md).

## Why Theseus?

The Ship of Theseus question is about replacing a ship one piece at a
time. Here I can move scoring back a version while the game keeps going.
