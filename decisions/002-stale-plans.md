# 002: Cancel a waiting plan after I change my mind

**Status:** done, the hub cancels it now

Say A is running and I ask for B. The hub makes a plan to go from A to B. Before it really happens I change my mind and ask for A again.

A is already running, so it looks like there's nothing to do. But the old plan is still sitting there, and the agent would deploy the version I just backed out of.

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

If the right version is already running and an open plan would replace it, the planner says `CancelPlan`.

If I ask for a third version, C, while A → B is still open, it says `Wait`. Let that plan finish, then the next loop works out how to get to C.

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

Two checks come before all of that. If I never asked for a version, it does nothing. If the agent never checked in, it waits.

## The race I was worried about

What if the hub cancels a plan at the same moment the agent starts it? My first idea was that both sides only update the plan if it's still `pending`, so whoever gets there first wins.

I ended up not needing that. The agent only checks in when it isn't doing anything, and the hub decides during that check-in. So there's no moment where both are grabbing the same plan. A plan is just `open` or closed.

## What else I looked at

| Option | Why not |
|---|---|
| Ignore the open plan | It can undo my revert |
| Only have the agent check again before starting | The version can still change between the check and the start |
| Stop a deploy that's already running | Stopping halfway needs its own safe rollback, way too much for v1 |

## The bad part

If I go back right after the agent starts, B still goes out for a little bit before A comes back. If deploys ever get slow enough that this really hurts, I'd look at stopping them safely.

## What changed

**[`14e74bd`](https://github.com/Yengner/theseus/commit/14e74bd)** Dec 20, +164 −0: planner: decide per service, cancel stale plans after a revert

| | File | What it adds |
|---|---|---|
| Added | [internal/planner/planner.go](../internal/planner/planner.go) | `Decide`, the whole diagram above in one function |
| Added | [internal/planner/planner_test.go](../internal/planner/planner_test.go) | A test for each case |
| Added | [decisions/002-stale-plans.md](002-stale-plans.md) | The first version of this note |

<details>
<summary>1 more file</summary>

- **Added:** [go.mod](../go.mod)

</details>

**[`abf0ba1`](https://github.com/Yengner/theseus/commit/abf0ba1)** Dec 21, +230 −3: hub: hand out plans and record results in mem *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [internal/hub/hub.go](../internal/hub/hub.go) | The hub really cancels the plan now. All in memory at this point |
| Added | [internal/hub/hub_test.go](../internal/hub/hub_test.go) | Has `TestRevertCancelsThePlan`, which is this exact story |
