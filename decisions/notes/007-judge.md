# When a feature starts failing

The tracker counts visits and errors. The judge decides whether one feature
looks unusually bad. The rescuer tests whether old actually works better.

```text
Visits ──► Tracker (last minute) ──► Judge
                                       ├── Shared feature in trouble? Tell a person
                                       └── Isolated failure? Try old
```

## What happens during a rescue?

```text
Trying ──► Send GET and HEAD requests to old while it's up
             │
             └── After 10 trial visits
                   ├── 2 or more failures ──► Rest for 5 minutes
                   └── 0 or 1 failure ──────► Hold traffic on old
                                                 │
                                          Hub saves the pin
                                                 ▼
                                               Pinned
```

During the trial, writes don't take part in the test. If old passes,
the router sends all methods to old while it waits for the hub to save
the pin. If old fails too, the router gives the feature a break before
trying again. See the [router thresholds](../../docs/router.md).
