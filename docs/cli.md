# CLI and feature maps

[Architecture](architecture.md) · [CLI source](../cmd/theseus/main.go)

When I add a page to Deepvisor, I want to know which feature owns it.
If I move reports to old, will the API it calls move too?

The [command list](commands.md) has the full syntax. Here I use `shop` as
a sample service so I can trace one request through the code.

| Command | What happens |
|---|---|
| `theseus build` | Builds the latest commit locally without changing traffic. |
| `theseus ship shop` | Builds, checks and switches to the latest commit. See [shipping](ship.md). |
| `theseus ready shop` | Explains whether new should become the backup. |
| `theseus versions shop` | Shows the pair saved by the hub. |
| `theseus use shop c@3003 b@3001` | Sets new first and old second. See [manual swaps](ship.md). |
| `theseus key` | Creates the local key once. It won't replace an existing key. |
| `theseus deploy shop shop:v2` | Asks the hub to make v2 the desired image. |
| `theseus status shop` | Shows the desired image, last agent report and plan history. |
| `theseus pin shop reports "page fails"` | Sends reports traffic to old. |
| `theseus pins shop` | Lists pinned features. |
| `theseus unpin shop reports "fixed"` | Removes the override so normal routing resumes. |

The CLI uses `http://127.0.0.1:7070` by default. Set `THESEUS_HUB` to
change its destination. See [API access](api.md#access) before sending a key.

## How a path becomes a feature

```text
Next.js app ── theseus init ──► theseus.yaml
                                     │
                              review the groups
                                     │
                                theseus map
                                     ▼
                              theseus.map.json ──► Router
```

From the app repo I run `theseus routes` to see
which feature owns each address and `theseus check` to catch mismatches.
For example, a reports page and its data endpoint may need to move together.

- `merge <into> <from>...` groups features or renames one.
- `share <feature>` reserves a switch for a person. `unshare` allows automatic switching again.
- After editing the groups, regenerate the map and restart the router so it loads the changes.

## What changed between commits?

`theseus fingerprint [commit]` gives each feature a short code based on its
entry files and the local files they import. A shared helper can change
several fingerprints. `theseus changed <old> [new]` compares two revisions.

Follow the code through [route discovery](../internal/routes),
[Git access](../internal/gitrepo) and [fingerprinting](../internal/fingerprint).
