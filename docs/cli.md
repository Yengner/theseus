# Giving scoring its own switch

[All commands](commands.md) · [Decision 014](../decisions/014-nested-features.md)

My test for GameTime is simple. If I break scoring, can I keep the game
page and home page on the new commit? First I need to see which feature
owns each address.

## What I run in GameTime

I commit the pages first. Theseus scans the last commit. If this is a
fresh repo, I run `theseus init` once to create `theseus.yaml`.

```bash
theseus routes
```

If scoring still belongs to games, I split it out. I quote the address
so zsh passes the brackets through to Theseus.

```bash
theseus split scoring '/games/[id]/scoring'
theseus check
theseus routes
theseus start
```

Here's what I expect when the two pages are separate.

```text
Address                 Before      After
/games/[id]             games       games
/games/[id]/scoring     games       scoring
```

The split covers the folder, including any pages below it. A scoring
API in another folder needs its own check. If I split a shared feature,
the new one stays shared until I deliberately unshare it.

## What I do after adding a page

```bash
theseus update
git diff -- theseus.yaml
theseus check
theseus start
```

The update keeps my existing groups. A page already covered by a folder
may need no YAML change at all. I still restart `theseus start` because the
router needs the new address. For a manual router I use `theseus map`.

```text
Last commit ──► theseus update ──► theseus.yaml     folders and owners
                                         │
                                    theseus start
                                         ▼
                               map.json             addresses for the router
```

## Did my scoring fix touch games too?

I run `theseus changed HEAD~1 HEAD` after a small commit. If I only
edited the scoring page, I expect scoring to change. If games changed
too, I check whether both pages import a file I touched.

[Route discovery](../internal/routes) · [Git snapshots](../internal/gitrepo) · [Fingerprinting](../internal/fingerprint)
