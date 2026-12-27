| Requested path | New app | Old app | Returns |
|---|---|---|---|
| `/login` | 🟢 Up | 🟢 Up | `newApp` |
| `/login` | 🔴 Down | 🟢 Up | `oldApp` |
| `/reports` | 🟢 Up | 🟢 Up | `oldApp` |
| `/reports` | 🟢 Up | 🔴 Down | `nil` |
| `/login` | 🔴 Down | 🔴 Down | `nil` |


             Browser
                │
                │ GET /login
                ▼
        Router (port 8090)
                │
                ▼
             choose()
                │
                ▼
          Is v == nil?
           /         \
         Yes          No
          │            │
          ▼            ▼
       503 Error    New app selected
                    AND static file?
                    /             \
                  Yes              No
                   │                │
                   ▼                ▼
            files.ServeHTTP    v.handler.ServeHTTP
                   │                │
                   ▼                ▼
             Try new app       Selected app
                   │            (new or old)
                 404?
                   │
                   ▼
             Try old app