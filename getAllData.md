```mermaid
    flowchart LR
    subgraph Fetch Data
    Start[Anmeldung in der Webanwendung] --> Fetch[Abruf alle Daten für den Benutzer]
    subgraph Fetch user_tables
    Usertables ---> usertables
    usertables["GET /usertables/user/all/{user_id}"]
    end
    subgraph Fetch geo_data
    Geometrie ---> geoData
    geoData["GET /geodata/user/all/{user_id}"]
    end
    subgraph Fetch projects
    Projects ---> projects
    projects["GET /projects/user/all/{user_id}"]
    end
    end

    Fetch --> Projects
    Fetch --> Usertables
    Fetch --> Geometrie
```