# 010: Changing the hub needs a secret key

Date: 2026-12-29
Status: accepted

## Problem

The hub listens only on this Mac, but it accepted changes from any program that
could reach it. A container can reach the Mac through `host.docker.internal`, so
the app being watched could have pinned features or changed what gets deployed.

## Decision

- Reading is open. Every other request needs the key.
- The key is one random value in `~/.theseus/key`, readable only by my user.
- `theseus key` makes it. It never prints it and never replaces it.
- The hub, router and agent refuse to start without it.
- App containers never get the key.

## Why a file and not an environment variable

Programs started from my terminal inherit its environment variables. The app
would have received the key when I ran `npm run dev`.

## What this does not protect against

- A program running as my user, including an AI agent, can read the file.
- There is one key for everything, so the hub can't tell who made a change.
- The key is sent without encryption, so the hub must stay on 127.0.0.1 until it
  has HTTPS.

## To replace the key

Delete `~/.theseus/key`, run `theseus key`, then restart the hub, router and agent.