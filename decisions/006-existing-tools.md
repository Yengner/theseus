# 006: Keep building, but reuse what already exists

**Status:** Draft. I still need to try these tools myself and fill in the last table.

## The situation

I searched for tools like this one, and every main piece already exists somewhere. I need to decide what is worth building and what I should just use.

## What I found

| Piece | Tools that do it |
| --- | --- |
| Deploy Docker without Kubernetes, with health checks | Kamal, Dokploy, Coolify |
| Flag risky database changes | Squawk, Atlas |
| Keep old and new columns side by side | pgroll |
| Turn off a feature when errors go up | LaunchDarkly |
| Label AI agent actions by whether they can be undone | Unwind, Revoco, RevertX |

I didn't find one tool that covers code, flags, and data together for a small team's monolith, and tests the undo before asking for approval. It was a quick search, so I shouldn't claim nobody has done it.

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

## Why

- I'm building this to learn, so the deploy loop is worth writing even though Kamal exists.
- A migration checker is a lot of rules to maintain, and Squawk already has them.
- Testing the undo first is the part I think matters most when AI agents make changes.

## To fill in after trying them

| Tool | What it does better than mine | What it's missing for me |
| --- | --- | --- |
| Kamal | | |
| Unwind | | |

## What would change my mind

If one of these already tests the undo before approval, I'd contribute to it or build on it instead of starting my own.
