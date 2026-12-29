# 009: Check new before making it the backup

**Status:** Accepted

## The situation
Theseus keeps two versions running. If a feature breaks on `new`, the
router can send it back to `old`. When I ship the next version, I don't
want to lose the only copy of that feature that still works.

## What I chose
Say A is `old`, B is `new`, and I'm shipping C. C becomes `new` either
way. If B looks healthy, it replaces A as the backup. Otherwise I keep A.

I keep A if any of these are true.

- The router's last report is more than 10 seconds old.
- B is down.
- A feature is pinned to A or is still switching over to it.
- The router flagged a feature for me to look at.
- At least 11% of visits to any one feature failed.

`theseus ready <service>` shows which version I'd keep and why.
It doesn't change anything.

## Why
While the router tests a broken feature on A, the hub can show zero
errors and no pin yet. The router reports when a switch is in progress
so I don't replace A halfway through that test.

## The downside
If nobody visited in the last minute, I can't tell how B handles real
requests. I warn about that, but a quiet minute alone won't stop B
from becoming the backup.
