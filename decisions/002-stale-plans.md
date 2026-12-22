# 002: Cancel a waiting plan after a revert

**Status:** Accepted. The planner does its part. The hub and agent still need to enforce it.

## The situation

Say version A is running and I ask for B. The hub creates a plan to go from A to B. Before the agent starts, I change my mind and ask for A again.

A is already running, so it looks like there's nothing to do. But the old plan is still waiting, and the agent would deploy the version I just backed out of.

```text
I ask for B          hub opens plan A → B
     │
     ▼
I go back to A       A is already running
     │
     ▼
Plan A → B is still open
     │
     ├── Ignored   → agent deploys B anyway (wrong)
     │
     └── Cancelled → A keeps running (right)
```

## What I chose

If the right version is already running and an open plan would replace it, the planner returns `CancelPlan`.

If I ask for a third version, C, while A → B is open, the planner returns `Wait`. The plan finishes first, and the next loop works out how to get to C.

```text
Is the version I want already running?
     │
     ├── Yes
     │    ├── Open plan goes somewhere else → CancelPlan
     │    └── Otherwise                     → DoNothing
     │
     └── No
          ├── A plan is open → Wait
          └── No plan is open → CreatePlan
```

The planner checks two things before any of this. If no version was requested, it does nothing. If the agent has never checked in, it waits.

## The race I have to handle

The hub might cancel a plan at the same moment the agent starts it. Only one of them can win:

```text
              plan is "pending"
              /               \
     hub cancels             agent claims
          │                       │
          ▼                       ▼
     "cancelled"              "running"
  agent can't start it     hub can't cancel it
```

Both sides update the plan only if it is still `pending`. Whoever gets there first wins, and the other one changes nothing. The hub must also cancel the exact plan ID it looked at, and only if the version I want hasn't changed since.

If the agent wins, it finishes the deploy. The next loop then creates a plan to go back to A.

## What else I looked at

| Option | Why not |
| --- | --- |
| Ignore the open plan | It can undo my revert |
| Only have the agent check again before starting | The version can still change between the check and the start |
| Interrupt a deploy that is already running | Stopping halfway needs its own safe rollback, which is too much for v1 |

## The downside

If I revert just after the agent starts, B still goes out for a short time before A comes back.

## What would change my mind

If deploys got slow enough that waiting for a bad one to finish really hurt, I'd look at interrupting them safely.
