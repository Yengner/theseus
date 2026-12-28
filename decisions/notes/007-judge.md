There are three parts: (1) decide, (2) count real visits, (3) act. We'll start with the decision, because it's pure logic and easy to test. It's your rule from earlier, turned into code.

visits ──► tracker ──► judge ──► pin reports
           (last       (your      (part 3)
           minute)      rule)





    errors jump
 on new ──────────────► trying: 10 page views go to old
   ▲                      │                    │
   │ rest 5 minutes       │ old fails too      │ old works
   └──────────────────────┘                    ▼
                                   holding: all visits go to old
                                               │ hub saves it
                                               ▼
                                            pinned