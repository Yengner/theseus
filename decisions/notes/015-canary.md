# 015: Canary releases

I like drawing this out because I keep coming back to one question. If v3 breaks while a few people are trying it, where does everyone go?

![The router sends a small group to v3, keeps everyone else on v2, and uses v1 for features already rolled back.](images/015-canary/traffic-flow.png)

## How I want this to work

I'd start with 5% of fans on v3. A cookie keeps each fan on the same version, so refreshing the page doesn't move them back and forth. If v3 looks healthy, I'd move to 25%, then 50%, then everyone.

The part I want to remember is why I need three versions. If v3 breaks, I can send its fans back to v2. I still need v1 for any features I'd already rolled back before I started the canary.

## What I want to test

What happens if I stop `theseus ship` halfway through? After 15 seconds, I want the router to end the canary on its own, send the v3 group back to v2, and keep the existing feature rollbacks in place.

## What changed

**[`3fb25ab`](https://github.com/Yengner/theseus/commit/3fb25ab)** Dec 31, +900 −107: Add gradual canary deployments with automatic rollback and outage overrides

| | File | What it adds |
|---|---|---|
| Added | [cmd/theseus/canary.go](../../cmd/theseus/canary.go) | The 5, 25, 50 steps, and stopping at the first sign of trouble. Also `--despite "why"` |
| Added | [internal/canary/canary.go](../../internal/canary/canary.go) | Decides if the canary is healthy, broken or too quiet to tell |
| Added | [cmd/theseus-router/canary.go](../../cmd/theseus-router/canary.go) | Picks who gets v3 with a cookie, and counts how it goes |
| Added | [internal/hub/canary.go](../../internal/hub/canary.go) | Remembers the canary, and ends it after 15 seconds if ship goes quiet |
| Added | [internal/api/canary.go](../../internal/api/canary.go) | What a canary looks like |
| Changed | [cmd/theseus-router/main.go](../../cmd/theseus-router/main.go) | Asks if a visitor gets the canary. Pinned features skip it |
| Changed | [cmd/theseus/ship.go](../../cmd/theseus/ship.go) | The Canary step |
| Changed | [internal/hub/store.go](../../internal/hub/store.go) | A table for it |
| Changed | [internal/api/router.go](../../internal/api/router.go) | The router's report includes the canary |
| Added | [internal/canary/canary_test.go](../../internal/canary/canary_test.go) | Tests for the decision |
| Added | [cmd/theseus/canary_test.go](../../cmd/theseus/canary_test.go) | Tests for `--despite` |
| Added | [cmd/theseus-router/canary_test.go](../../cmd/theseus-router/canary_test.go) | Visitors stay where they are, and counts start over at each step |
| Added | [internal/hub/canary_test.go](../../internal/hub/canary_test.go) | It ends when ship goes quiet, which is the test I wanted above |
| Added | [decisions/notes/images/015-canary/traffic-flow.png](images/015-canary/traffic-flow.png) | The drawing |

<details>
<summary>7 more files</summary>

- **Added:** [decisions/notes/014-version-skew.md](014-version-skew.md), [decisions/notes/015-canary.md](015-canary.md), [decisions/notes/images/README.md](images/README.md)
- **Changed:** [cmd/theseus/help.go](../../cmd/theseus/help.go), [cmd/theseus/main.go](../../cmd/theseus/main.go), [docs/commands.md](../../docs/commands.md), [internal/hub/http.go](../../internal/hub/http.go)

</details>

Showing it on the dashboard isn't committed yet:

| | File | What it adds |
|---|---|---|
| Changed | [web/src/Copies.tsx](../../web/src/Copies.tsx) | The Canary row, and its wire |
| Changed | [web/src/Features.tsx](../../web/src/Features.tsx) | The Canary column, and a row for "other" |
| Changed | [web/src/state.ts](../../web/src/state.ts) | The numbers behind both |
| Changed | [web/src/api.ts](../../web/src/api.ts), [web/src/styles.css](../../web/src/styles.css) | The canary's data and its color |
| Changed | [web/dev/demo.ts](../../web/dev/demo.ts) | Fake canaries to look at |
| Tests | [web/test/state.test.js](../../web/test/state.test.js) | Percentages, the red rule, features on old |
