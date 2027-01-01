# 014: When the page and the API are different versions

With two versions running, a page from one can end up talking to the other. This is what I tried:

| What happens | Today |
|---|---|
| A rolled-back page calls an API that changed | **Breaks, and Theseus sees a 200** |
| Form on a rolled-back page | Works |
| Form in a tab opened before the rollback | Fails with 409 |
| Form or API call in a tab still open when you ship | Fails |
| Clicking from a v42 page to a v41 page | Works, with a full reload |

The first one is the worst. The button does nothing, and Theseus never finds out.

## What I didn't test

Requests that come from outside the app:

| Who's calling | What to do |
|---|---|
| OAuth callback | v41 may start a login that v42 finishes, so keep the login data readable by both |
| Webhooks | Save each event's ID so repeats are ignored. Return an error if it fails, so the sender tries again (Stripe retries for up to 3 days) |
| Scheduled jobs | Run them on one version only, never both |
| Database | Add the new shape, move everything over, then remove the old one |

## What changed

Only this note so far, no code for it.

**[`3fb25ab`](https://github.com/Yengner/theseus/commit/3fb25ab)** Dec 31, +900 −107: Add gradual canary deployments with automatic rollback and outage overrides *(only the files for this)*

| | File | What it adds |
|---|---|---|
| Added | [decisions/notes/014-version-skew.md](014-version-skew.md) | This note, it went in with the canary |
