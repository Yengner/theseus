# 015 · Canary releases

I like drawing this out because I keep coming back to one question. If v3 breaks while a few people are trying it, where does everyone go?

![The router sends a small group to v3, keeps everyone else on v2, and uses v1 for features already rolled back.](images/015-canary/traffic-flow.png)

## How I want this to work

I'd start with 5% of fans on v3. A cookie keeps each fan on the same version so refreshing the page doesn't move them back and forth. If v3 looks healthy, I'd move to 25%, then 50%, then everyone.

The part I want to remember is why I need three versions. If v3 breaks, I can send its fans back to v2. I still need v1 for any features I'd already rolled back before I started the canary.

## What I want to test

What happens if I stop `theseus ship` halfway through? After 15 seconds, I want the router to end the canary on its own, send the v3 group back to v2, and keep the existing feature rollbacks in place.
