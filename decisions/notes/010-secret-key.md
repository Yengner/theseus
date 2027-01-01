# 010: Changing the hub needs a secret key

Dec 29, 2026. Going with it

The hub only listens on this Mac, but it took changes from any program that could reach it. And a container can reach the Mac through `host.docker.internal`. So the app being watched could've pinned features or changed what gets deployed. Not good.

## What I chose

- Reading is open. Everything else needs the key.
- The key is one random value in `~/.theseus/key`, and only my user can read it.
- `theseus key` makes it. It never prints it and never replaces it.
- The hub, router and agent refuse to start without it.
- App containers never get it.

Why a file and not an environment variable? Programs I start from my terminal get its environment variables too. So the app would've gotten the key when I ran `npm run dev`.

## What this doesn't protect against

- Any program running as my user can read the file, and that includes an AI agent.
- There's one key for everything, so the hub can't tell who made a change.
- The key is sent without encryption, so the hub has to stay on 127.0.0.1 until it has HTTPS.

## To replace the key

1. Delete `~/.theseus/key`
2. Run `theseus key`
3. Restart the hub, router and agent

## What changed

**[`6ef4e9f`](https://github.com/Yengner/theseus/commit/6ef4e9f)** Dec 29, +242 −7: feat: require a secret key to change the hub

| | File | What it adds |
|---|---|---|
| Added | [internal/key/key.go](../../internal/key/key.go) | Makes and reads the key |
| Added | [internal/hub/key.go](../../internal/hub/key.go) | Says no to any change without it |
| Added | [internal/hub/key_test.go](../../internal/hub/key_test.go) | Tests for that |
| Changed | [internal/api/client.go](../../internal/api/client.go) | Sends the key with changes |
| Changed | [cmd/theseus/main.go](../../cmd/theseus/main.go) | `theseus key` |
| Changed | [cmd/hub/main.go](../../cmd/theseus-hub/main.go) | Won't start without a key |
| Changed | [cmd/router/main.go](../../cmd/theseus-router/main.go) | Same |
| Changed | [cmd/agent/main.go](../../cmd/agent/main.go) | Same |
| Changed | [demo/start.sh](../../demo/start.sh) | Makes a key for the demo |
| Added | [decisions/notes/010-secret-key.md](010-secret-key.md) | This note |

<details>
<summary>1 more file</summary>

- **Changed:** [cmd/router/pins_test.go](../../cmd/theseus-router/pins_test.go)

</details>
