# 016: Picking a lane

**Status:** building it now

The idea is that today, fixing a typo and changing the database get the same tests. Which is way too much for some and sometimes too little for others.

I want a way to read the changes and say how much testing it needs and why, with approval from the user. And make sure any agents working on the code do it as well.

## The lanes

| Lane | When | What it goes through |
|---|---|---|
| **no-ship** | Nothing that runs changed | DEV, then merge. You don't ship it |
| **quick** | One feature | DEV, merge, canary |
| **standard** | Several features, a new page, or Theseus can't tell | DEV, UAT, merge, canary |
| **careful** | Login, the database, or the rules | DEV, UAT with every test, merge, canary |

The strictest file wins. And it goes by the rules from *before* the change, so a change can't loosen the rules it's judged by.

## What changed

Not committed yet.

| | File | What it adds |
|---|---|---|
| Added | [internal/lane/lane.go](../internal/lane/lane.go) | The four lanes, and three small helpers |
| Added | [internal/lane/pick.go](../internal/lane/pick.go) | Picks the lane, with a reason for each file |
| Added | [cmd/theseus/lane.go](../cmd/theseus/lane.go) | The `theseus lane` command. It reads the app before and after your change |
| Changed | [internal/fingerprint/config.go](../internal/fingerprint/config.go) | A `lanes:` section in theseus.yaml |
| Changed | [internal/routes/draft.go](../internal/routes/draft.go) | Keeps that section when Theseus rewrites the file |
| Changed | [internal/gitrepo/gitrepo.go](../internal/gitrepo/gitrepo.go) | `Changed`, the files that are different from main |
| Changed | [cmd/theseus/main.go](../cmd/theseus/main.go) | Adds the command |
| Changed | [cmd/theseus/help.go](../cmd/theseus/help.go), [docs/commands.md](../docs/commands.md) | Help and docs |
| Tests | [internal/lane/lane_test.go](../internal/lane/lane_test.go), [cmd/theseus/lane_test.go](../cmd/theseus/lane_test.go), [internal/routes/write_test.go](../internal/routes/write_test.go) | Each lane, and that a change can't loosen its own rules |
