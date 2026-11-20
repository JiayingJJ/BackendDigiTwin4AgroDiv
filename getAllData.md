```mermaid
    flowchart LR
    subgraph Fetch Data
    Start[Anmeldung in der Webanwendung] --> Fetch[Abruf alle Daten für den Benutzer]
    subgraph Fetch user_tables
    Usertables ---> usertables
    usertables["GET /usertables/user/all/{<span style='color:red'>user_id</span>}"]
    usertables_own["GetUserTablesWithUserId"]
    usertables_shared_as_member_project_ids["GetProjectIdsFromProjectsWithShared"]
	usertables_shared_as_member["GetAllSharedUserTablesWithProjectId"]
    usertables_shared_as_creator_project_ids["GetProjectsWithUserId"]
    usertables_shared_as_creator["GetAllUserTablesWithProjectId"]
    usertables --user_tables.user_id = <span style='color:red'>user_id</span>--> usertables_own
    usertables --projects.members enthält <span style='color:red'>user_id</span>--> usertables_shared_as_member_project_ids
    usertables_shared_as_member_project_ids --user_tables.project_id = <span style='color:blue'>project_id</span> AND user_tables.user_id != <span style='color:red'>user_id</span>--> usertables_shared_as_member
    usertables --projects.creator_id = <span style='color:red'>user_id</span>--> usertables_shared_as_creator_project_ids
    usertables_shared_as_creator_project_ids --user_tables.project_id = <span style='color:blue'>project_id</span>--> usertables_shared_as_creator
    usertables_shared_as_creator_project_ids -.<span style='color:blue'>project_id</span>.-> usertables_shared_as_creator
    usertables_shared_as_member_project_ids -.<span style='color:blue'>project_id</span>.-> usertables_shared_as_member

    end

    subgraph Fetch geo_data
    Geometrie ---> geoData
    geoData["GET /geodata/user/all/{<span style='color:red'>user_id</span>}"]
    geoData_own[GetGeoDataWithUserId]
    geoData_shared_as_member["GetGeoDataInfoFromProjectsWithShared"]
    geoData_shared_as_creator["GetGeoDataFromProjectsWithCreatorId"]
    geoData--geo_data.user_id = <span style='color:red'>user_id</span> -->geoData_own
    geoData--projects.members enthält <span style='color:red'>user_id</span> -->geoData_shared_as_member
    geoData--projects.creator_id = <span style='color:red'>user_id</span>-->geoData_shared_as_creator
    geoData_own --Array[geo_data.id]--> GetGeoDataWithId
    geoData_shared_as_member --Array[geo_data.id]--> GetGeoDataWithId
    geoData_shared_as_creator --Array[geo_data.id]--> GetGeoDataWithId
    end

    subgraph Fetch projects
    Projects ---> projects
    projects["GET /projects/user/all/{<span style='color:red'>user_id</span>}"]
    projects_own[GetProjectsWithUserId]
    projects_shared[GetAllProjectsWithSharedFromAUser]
    projects --projects.creator_id = <span style='color:red'>user_id</span>--> projects_own
    projects --projects.members enthält <span style='color:red'>user_id</span>--> projects_shared
    end
    end

    Fetch ---> Projects
    Fetch ---> Usertables
    Fetch ---> Geometrie

```