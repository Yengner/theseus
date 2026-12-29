# Known gaps

## What if the agent crashes just after a rollback?

A is running again, but the hub never got the result. When the agent
checks back in, it can be handed the same bad plan again.

Before I rely on this, I want to save the result to disk and test a
restart between restoring A and sending the result to the hub.
