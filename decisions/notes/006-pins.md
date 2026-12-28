                    
                    
                    
                    Router
                      │
          ┌───────────┴───────────┐
          ▼                       ▼
     New Version             Old Version
       (3001)                  (3002)
          │                       │
       /login                 /reports 📌
       /dashboard             /api/reports 📌
       /settings
       /profile

Feature rollback system:           
        Admin / API
               │
          Pin / Unpin
               │
               ▼
              Hub
               │
            Database
               │
         Active pin list
               │
               ▼
             Router
            /      \
         New        Old