```mermaid
    flowchart LR
    subgraph Client
        UI[Web app]
        Cache[(SQLite in OPFS)]
        UI ---> Cache
    end
    subgraph Server
        API[API gateway]
    end
    subgraph Storage
        DB[(PostgreSQL)]
    end
    UI ---> API
    API ---> DB
```
