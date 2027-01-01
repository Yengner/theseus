# 013: Check each feature before anyone sees it

One health page saying OK doesn't mean every page works. So now ship opens every page on the new copy first.

```text
Start the new copy ─► Check each feature ─► Switch visitors
                            │ broken
                            └─► remove it, visitors see nothing
```

- Each page gets loaded 3 times, because a page that only fails sometimes is broken too.
- If a page fails, it checks the copy people use today. If today's is broken the same way, it says it can't tell, and doesn't ship.
- If a page asks for a login, that counts as working, but it only saw the login check.
- A page like `/games/[id]` needs a real example under `try` in `theseus.yaml`. Without one it says `NOT CHECKED`.

## What changed

The Runs page for the dashboard went in with the same commit.

**[`1de570c`](https://github.com/Yengner/theseus/commit/1de570c)** Dec 30, +822 −30: Check every feature on the new copy before anyone sees it

| | File | What it adds |
|---|---|---|
| Changed | [cmd/theseus/ship.go](../../cmd/theseus/ship.go) | The new step, between starting the copy and switching |
| Added | [internal/precheck/precheck_test.go](../../internal/precheck/precheck.go) | Loads the pages and says if they're broken. I named it `_test` by accident |
| Added | [internal/routes/examples.go](../../internal/routes/examples.go) | Which real addresses to open for each feature |
| Changed | [internal/fingerprint/config.go](../../internal/fingerprint/config.go) | `try` in theseus.yaml |
| Changed | [internal/routes/check.go](../../internal/routes/check.go) | Complains if an example belongs to another feature |
| Changed | [internal/routes/draft.go](../../internal/routes/draft.go) | Keeps `try` when Theseus rewrites the file |
| Added | [web/src/Runs.tsx](../../web/src/Runs.tsx) | The Runs page on the dashboard |
| Added | [web/src/Output.tsx](../../web/src/Output.tsx) | A step's output, with search and follow |
| Added | [web/src/output.ts](../../web/src/output.ts) | The logic behind it |
| Added | [web/test/output.test.js](../../web/test/output.test.js) | Tests for it |
| Added | [decisions/notes/013-health.md](013-health.md) | This note |

<details>
<summary>9 more files</summary>

- **Changed:** [cmd/theseus-router/report_test.go](../../cmd/theseus-router/report_test.go), [internal/routes/write_test.go](../../internal/routes/write_test.go), [web/dev/demo.ts](../../web/dev/demo.ts), [web/src/App.tsx](../../web/src/App.tsx), [web/src/Overview.tsx](../../web/src/Overview.tsx), [web/src/api.ts](../../web/src/api.ts), [web/src/state.ts](../../web/src/state.ts), [web/src/styles.css](../../web/src/styles.css), [web/src/time.ts](../../web/src/time.ts)

</details>

**[`bf84910`](https://github.com/Yengner/theseus/commit/bf84910)** Dec 30, +2 −3: Removed _test from precheck.go

| | File | What it adds |
|---|---|---|
| Moved | `internal/precheck/precheck_test.go` → [internal/precheck/precheck.go](../../internal/precheck/precheck.go) | Fixed the name. Go skips `_test` files in a normal build |
| Changed | [cmd/theseus/ship.go](../../cmd/theseus/ship.go) | Only the order of the imports |
