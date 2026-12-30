# 014: Let scoring move without moving the whole game

**Status** Accepted

## The question

If I break the scoring page, why should someone looking at the game
have to use the old version too? Both pages live under `games/`, which
made it convenient to group them together until I wanted to split them.

## What I chose

The most specific matching entry wins. I can leave the broad games
entry alone and add one smaller entry for scoring.

```text
app/games/                              games
└── [id]/
    ├── page.tsx                        games
    └── scoring/                        scoring
        ├── page.tsx                    scoring
        └── form.tsx                    scoring
```

I use the same rule when I check the config, build the router map and
pick the starting files for a fingerprint. Two features claiming the
exact same entry still give me an error. A split also keeps the parent's
shared flag, so it won't accidentally enable automatic switching.

## What can still change together?

If the game page imports a helper from scoring, that helper still matters
to both fingerprints. That's a dependency worth seeing. Sharing a parent
folder alone shouldn't have the same effect.

[The GameTime example](../docs/cli.md) · [Ownership rules in Go](../internal/fingerprint/owners.go)
