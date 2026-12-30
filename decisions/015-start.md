# 015: Start an app from its own repo

**Status** Accepted

I kept typing `gametime`, the map path and `-health /` even though I was
already in GameTime and had written those choices down in `theseus.yaml`.
I wanted to open a terminal there, run `theseus start` and see a URL.

```text
GameTime repo    ──► theseus start ──► router on 8090 ──┐
                                                        ├── hub on 7070
Deepvisor repo   ──► theseus start ──► router on 8091 ──┘
```

Those are example addresses. Each router looks for a free port, and
the first window that starts the hub owns it. If I close that window,
the other router keeps serving from its last known state.

## Why checking for a free port wasn't enough

Deepvisor had a copy on 3003. It was stopped, so GameTime could bind
that port too. Both apps ended up claiming the same backup port.

I now ask the hub for every saved app port before shipping, then check
what's listening locally. During a first ship I also skip the first copy's
port because the hub hasn't saved it yet.

This keeps a stopped copy's port out of the next search. It doesn't
repair an existing overlap or lock a port between two simultaneous ships.
I ship one app at a time and check both pairs before restarting a stopped
app that shared a port.

## What I kept

Scripts can still say `theseus pins gametime`. I can leave the name out
inside the repo. For now `theseus` opens grouped help. The [interactive
menu](notes/012-cli.md) is still an idea.
