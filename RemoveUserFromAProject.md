```mermaid
    flowchart TD
    subgraph Entfernung eines Nutzers von einem Projekt
    Fetch([PUT /projects/project/remove/member])

    subgraph Aktualisierung in user_tables
    Usertables --user_tables.project_id = <span style='color:blue'>project_id</span> AND user_tables.user_id = <span style='color:red'>member_id</span> return <span style='color:yellow'>Array[user_tables.id]</span>--> Schritt6
    Schritt6 --user_tables.project_id = NULL if user_tables.id = <span style='color:yellow'>Array[user_tables.id]</span>--> Schritt7
    Schritt6[GetUserTablesWithProjectIdAndUserId]
    Schritt7[RemoveProjectFromUserTable]
    end

    subgraph Aktualisierung in projects
    Projects --in projects.members löschen <span style='color:red'>member_id</span> mit projects.id = <span style='color:blue'>project_id</span>--> Schritt1
    Projects --projects.id = <span style='color:blue'>project_id</span> return <span style='color:purple'>Array[projects.geo_ids von <span style='color:blue'>project_id</span>]</span>--> Schritt2
    Schritt1[RemoveMemeberWithUserId]
    Schritt2[GetGeoDataFromProjectsWithId]
    end

    subgraph Aktualisierung in geo_data
    Geometrie --geo_data.user_id = <span style='color:red'>member_id</span> return <span style='color:green'> Array[geo_data.id von <span style='color:red'>member_id</span>]</span>--> Schritt4
    Schritt4[GetGeoDataWithUserId]
    end

    condition{"<span style='color:purple'>Array[projects.geo_ids von <span style='color:blue'>project_id</span>]</span> = <span style='color:green'> Array[geo_data.id von <span style='color:red'>member_id</span>]</span>"}
    Schritt2--->condition
    Schritt4--->condition
    condition--geo_data.project_ids löschen <span style='color:blue'>project_id</span>--> Schritt5
    condition--projects.geo_ids löschen <span style='color:green'> Array[geo_data.id von <span style='color:red'>member_id</span>]</span>-->  Schritt3
    Schritt3[RemoveGeoDataWithGeoDataId]
    Schritt5[RemoveProjectIdInGeoData]

    end

    Fetch --<span style='color:red'>member_id</span> <span style='color:blue'>project_id</span>--> Projects
    Fetch --<span style='color:red'>member_id</span> <span style='color:blue'>project_id</span>--> Usertables
    Fetch --<span style='color:red'>member_id</span> <span style='color:blue'>project_id</span>--> Geometrie
```