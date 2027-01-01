# 005: How a request reaches the app

Example: `/reports` is pinned to old, and `/login` can use either one. A pin keeps people away from a feature I know is broken.

| Path | New app | Old app | What `choose` picks |
|---|---|---|---|
| `/login` | Up | Up | `newApp` |
| `/login` | Down | Up | `oldApp` |
| `/reports` | Up | Up | `oldApp` |
| `/reports` | Up | Down | `nil` |
| `/login` | Down | Down | `nil` |

```text
Browser request
  └── Router (8090) calls choose()
        ├── No safe version ──► 503 Service Unavailable
        ├── Old selected ─────► Forward to old
        └── New selected
              ├── Ordinary path ──► Forward to new
              └── /_next/static/ ─► Try new first
                                      └── 404? Try old
```

The static file part is for a browser that still needs a file from the last release. A 404 on a normal page doesn't get retried.

During a canary there's one more question before all this: does this visitor get the canary? A pinned feature always skips that. See [015](015-canary.md) and the [router guide](../../docs/router.md).

## What changed

**[`9837487`](https://github.com/Yengner/theseus/commit/9837487)** Dec 23, +82 −0: feat: route pinned features to the old version

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/main.go](../../cmd/theseus-router/main.go) | The first router. The pinned paths were written right in the code |
| Added | [cmd/router/main_test.go](../../cmd/theseus-router/main_test.go) | Tests for which paths use old |

**[`938a939`](https://github.com/Yengner/theseus/commit/938a939)** Dec 23, +543 −7: feat: add feature fingerprints and version router

| | File | What it adds |
|---|---|---|
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | The static file retry |
| Added | [internal/fingerprint/fingerprint.go](../../internal/fingerprint/fingerprint.go) | A short code per feature that changes when its files, or anything it imports, change |
| Added | [internal/fingerprint/config.go](../../internal/fingerprint/config.go) | Reads the features from the config file |
| Added | [internal/gitrepo/gitrepo.go](../../internal/gitrepo/gitrepo.go) | Reads files from a commit without checking it out |
| Added | [cmd/mini/fingerprint.go](../../cmd/theseus/fingerprint.go) | The `fingerprint` and `changed` commands |
| Added | [internal/fingerprint/fingerprint_test.go](../../internal/fingerprint/fingerprint_test.go) | Shared code changes it, test files don't |

<details>
<summary>5 more files</summary>

- **Added:** [decisions/notes/004-rules.md](004-rules.md)
- **Changed:** [.gitignore](../../.gitignore), [cmd/mini/main.go](../../cmd/theseus/main.go), [go.mod](../../go.mod), [go.sum](../../go.sum)

</details>

**[`c883b77`](https://github.com/Yengner/theseus/commit/c883b77)** Dec 27, +145 −7: feat: send traffic to the old version when the new one crashes

| | File | What it adds |
|---|---|---|
| Added | [cmd/router/version.go](../../cmd/theseus-router/version.go) | `choose`, and checking if each copy is up |
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | Uses `choose` for every request |
| Added | [cmd/router/version_test.go](../../cmd/theseus-router/version_test.go) | The table above as a test |
| Added | [decisions/notes/005-router-flow.md](005-router-flow.md) | This note |
