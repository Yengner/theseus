# Three things I keep mixing up

When I look at a service and see two different versions, I need to ask
which question each value answers.

| Question | Example after a rollback |
|---|---|
| What did I ask for? | I asked for B. |
| What's running? | The agent last saw A. |
| What happened? | B failed its health check and the agent restored A. |

If I only look at the first two rows, it seems obvious that I should
deploy B. The third row tells me I'd be trying the same broken image
again. That's how a display choice can turn into a deploy loop.

I use the same distinction when [switching the router](../../docs/hub.md).
The hub can save a pair before the router starts using it.
