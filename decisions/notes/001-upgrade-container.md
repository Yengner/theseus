# Upgrade a real container

## Before
Problem: replace nginx 1.27 with 1.28, recover if it breaks
Must never happen: the service is left down
My guess: stop the old one, start the new one
What could break: bad image, failed health check
Prediction: works, since the unit tests pass

## After
What happened: name conflict, and the rollback failed too
Why I was wrong: I thought stopping a container frees its name
Rule for next time: test against the real thing early