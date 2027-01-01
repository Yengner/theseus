# 014: Let scoring move without moving the whole game

**Status:** going with it

If I break the scoring page, why should someone looking at the game have to use the old version too? Both pages live under `games/`, which was nice for grouping them together until I wanted to split them.

So the most exact entry wins. I can leave the big games entry alone and add one smaller entry for scoring.

```text
app/games/                              games
└── [id]/
    ├── page.tsx                        games
    └── scoring/                        scoring
        ├── page.tsx                    scoring
        └── form.tsx                    scoring
```

It's the same rule everywhere: checking the config, building the router map, and picking the files for a fingerprint. Two features claiming the exact same entry is still an error.

A split also keeps the parent's shared flag. That way splitting something doesn't turn on automatic switching by accident.

## What can still change together?

If the game page imports a helper from scoring, that helper still counts for both fingerprints. That's a real dependency and I want to see it. Just sharing a parent folder shouldn't do the same thing.

[The GameTime example](../docs/cli.md) · [The rule in Go](../internal/fingerprint/owners.go)

## What changed

**[`8a5a31c`](https://github.com/Yengner/theseus/commit/8a5a31c)** Dec 29, +275 −26: feat: split features and keep theseus.yaml up to date

| | File | What it adds |
|---|---|---|
| Added | [internal/fingerprint/owners.go](../internal/fingerprint/owners.go) | The rule, most exact entry wins |
| Added | [internal/routes/update.go](../internal/routes/update.go) | `Split`, and `Update` which adds new pages and drops deleted ones |
| Changed | [cmd/theseus/routes.go](../cmd/theseus/routes.go) | `theseus split` and `theseus update` |
| Changed | [internal/fingerprint/fingerprint.go](../internal/fingerprint/fingerprint.go) | Uses the same rule |
| Changed | [internal/routes/check.go](../internal/routes/check.go) | Same, its own version of the rule is gone |
| Changed | [internal/routes/table.go](../internal/routes/table.go) | Same |
| Added | [internal/routes/update_test.go](../internal/routes/update_test.go) | Splitting scoring, and keeping the groups I made myself |

<details>
<summary>3 more files</summary>

- **Changed:** [cmd/theseus/main.go](../cmd/theseus/main.go), [internal/routes/draft.go](../internal/routes/draft.go), [internal/routes/route_test.go](../internal/routes/route_test.go)

</details>
