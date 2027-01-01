# 006: Keep building, but reuse what already exists

**Status:** draft. I still need to try these tools myself and fill in the last table

I searched for tools like this one, and every main piece already exists somewhere. So I need to decide what's worth building and what I should just use.

## What I found

| Piece | Tools that do it |
|---|---|
| Deploy Docker without Kubernetes, with health checks | Kamal, Dokploy, Coolify |
| Flag risky database changes | Squawk, Atlas |
| Keep old and new columns side by side | pgroll |
| Turn off a feature when errors go up | LaunchDarkly |
| Label AI agent actions by whether they can be undone | Unwind, Revoco, RevertX |

I didn't find one tool that does code, flags and data together for a small team's monolith, and tests the undo before asking for approval. But it was a quick search, so I shouldn't go around saying nobody has done it.

## What I'm leaning toward

```text
Does a good tool already do this piece?
     │
     ├── Yes, and building it teaches me little → Use it
     │      Squawk, pgroll
     │
     ├── Yes, but building it is the point → Build it, compare
     │      planner, agent, rollback
     │
     └── Not that I found → Build it, this is the focus
            testing the undo before approval
```

- I'm building this to learn, so the deploy loop is worth writing even though Kamal exists.
- A migration checker is a lot of rules to keep up with, and Squawk already has them.
- Testing the undo first is the part I think matters most when AI agents are making changes.

If one of these already tests the undo before approval, I'd rather contribute to it or build on it than start my own.

## To fill in after trying them

| Tool | What it does better than mine | What it's missing for me |
|---|---|---|
| Kamal | | |
| Unwind | | |

## What changed

No code for this one, only notes.

**[`5a65308`](https://github.com/Yengner/theseus/commit/5a65308)** Dec 21, +391 −81: docs: record design decisions 001-006

| | File | What it adds |
|---|---|---|
| Added | [decisions/001-language.md](001-language.md) | Go |
| Changed | [decisions/002-stale-plans.md](002-stale-plans.md) | Rewrote the first version |
| Added | [decisions/003-replace-strategy.md](003-replace-strategy.md) | Stop then start |
| Added | [decisions/004-docker-cli.md](004-docker-cli.md) | The docker command |
| Added | [decisions/005-unique-containers.md](005-unique-containers.md) | Names and labels |
| Added | [decisions/006-existing-tools.md](006-existing-tools.md) | This one |
