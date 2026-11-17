package handlers

import (
	"database/sql"
	"encoding/json"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"log"
	"net/http"
)

// HandlerCreateProjects godoc
// @Summary Create Project
// @Description Create a new project
// @Tags projects
// @Accept json
// @Produce      json
// @Param project body CreateProjectsParametersSwagger true "Project Daten" SchemaExmaple({"name": "Test Project", "geo_ids": ["uuid1"], "creator_id": "uuid", "members": ["uuid1", "uuid2"], "created_at": "2026-07-19 12:21:10.561", "updated_at": "2026-07-19 12:21:10.659", "data_status": "pending"})
// @Success      200   {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project [post]
func (cfg *ApiConfig) HandlerCreateProjects(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := CreateProjectsParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nullRawMsgMembers := pqtype.NullRawMessage{
		RawMessage: params.Members,
		Valid:      params.Members != nil,
	}
	nullRawMsgGeoIds := pqtype.NullRawMessage{
		RawMessage: params.GeoIds,
		Valid:      params.GeoIds != nil,
	}
	nsDescription := sql.NullString{String: params.Description, Valid: true}

	project, err := cfg.DB.CreateProject(r.Context(), database.CreateProjectParams{
		ID:          uuid.New(),
		Name:        params.Name,
		CreatorID:   params.CreatorID,
		Members:     nullRawMsgMembers,
		GeoIds:      nullRawMsgGeoIds,
		Description: nsDescription,
		CreatedAt:   params.CreatedAt,
		UpdatedAt:   params.UpdatedAt,
		DataStatus:  params.DataStatus,
	})
	log.Println(project)
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerDeleteProjectWithId godoc
// @Summary      Delete a project with id
// @Description  Delete a project with id
// @Tags         projects
// @Accept json
// @Param projects body DeleteParameters true "updata statue" SchemaExmaple({"data_status": "pending", "deleted_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/remove/project/{id} [delete]
func (cfg *ApiConfig) HandlerDeleteProjectWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idUUID, errUUID := uuid.Parse(id)
	if errUUID != nil {
		log.Println(errUUID)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get project")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := DeleteParameters{}
	err := decoder.Decode(&params)
	ns := sql.NullTime{Time: params.DeletedAt, Valid: true}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	project, err := cfg.DB.DeleteAProjectWithId(r.Context(), database.DeleteAProjectWithIdParams{
		DeletedAt:  ns,
		DataStatus: params.DataStatus,
		ID:         idUUID,
	})
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerGetAllProjects godoc
// @Summary      Get all project
// @Description  Get all project
// @Tags         projects
// @Success      200  {array}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects [get]
func (cfg *ApiConfig) HandlerGetAllProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := cfg.DB.GetAllProjects(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get users_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseProjectsToProjects(projects))
}

// HandlerGetProjectWithId godoc
// @Summary      Get a project with project id
// @Description  Get a project with project id
// @Tags         projects
// @Success      200  {object}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/project/{id} [get]
func (cfg *ApiConfig) HandlerGetProjectWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if id == "" {
		respondWithError(w, http.StatusBadRequest, "Id is required")
		return
	}
	idUUID, err := uuid.Parse(id)
	project, err := cfg.DB.GetProjectsWithId(r.Context(), idUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get project")
		return
	}
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerGetProjectWithCreatorId godoc
// @Summary      Get projects with same creator
// @Description  Get projects with creator id
// @Tags         projects
// @Success      200  {array}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/{creator_id} [get]
func (cfg *ApiConfig) HandlerGetProjectWithCreatorId(w http.ResponseWriter, r *http.Request) {
	creator_id := chi.URLParam(r, "creator_id")

	if creator_id == "" {
		respondWithError(w, http.StatusBadRequest, "Id is required")
		return
	}
	idUUID, err := uuid.Parse(creator_id)
	projects, err := cfg.DB.GetProjectsWithUserId(r.Context(), idUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get projects")
		return
	}
	respondWithJson(w, http.StatusOK, databaseProjectsToProjects(projects))
}

// HandlerUpdateProjectStatus godoc
// @Summary      Update project object status
// @Description  Update project object status with project id
// @Tags         projects
// @Produce      json
// @Param        project  body UpdateStatusParameters  true  "Project data"  SchemaExample({"id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/project/setDataStatus [put]
func (cfg *ApiConfig) HandlerUpdateProjectStatus(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateStatusParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	project, err := cfg.DB.UpdateProjectStatus(r.Context(), database.UpdateProjectStatusParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated project: ", project)
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerUpdateProjectMembers godoc
// @Summary      Add a member in a project
// @Description  Add a member in a project with user id
// @Tags         projects
// @Produce      json
// @Param        project  body UpdateProjectMembersParametersSwagger  true  "Project and member Daten"  SchemaExample({"members": [{"id1", "id2"}], "id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project/members [put]
func (cfg *ApiConfig) HandlerUpdateProjectMembers(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateProjectMembersParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	log.Printf("params.Properties: %s", string(params.Members))

	project, err := cfg.DB.UpdateMembersWithUserId(r.Context(), database.UpdateMembersWithUserIdParams{
		Column1:    params.Members,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerGetAllProjectsWithSharedFromAUser godoc
// @Summary      Get projects shared by the others
// @Description  Get projects shared by the others with user id, the user id is as a elem in projects.members
// @Tags         projects
// @Success      200  {array}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/shared/{user_id} [get]
func (cfg *ApiConfig) HandlerGetAllProjectsWithSharedFromAUser(w http.ResponseWriter, r *http.Request) {
	user_id := chi.URLParam(r, "user_id")
	log.Println("user_id: ", user_id)

	if user_id == "" {
		respondWithError(w, http.StatusBadRequest, "Id is required")
		return
	}
	projects, err := cfg.DB.GetAllProjectsWithSharedFromAUser(r.Context(), user_id)
	log.Println("projects: ", projects)

	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get projects")
		return
	}
	respondWithJson(w, http.StatusOK, databaseProjectsToProjects(projects))
}

// HandlerUpdateProjectInfo godoc
// @Summary      Update info for a project
// @Description  Update info for a project
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        project  body  UpdateProjectInfoParameters  true  "Project data"  SchemaExample({"id": "uuid", "name": "project_name", "description": "description of project", "updated_at": "2026-07-19 12:21:10.659", "data_status": "pending"})
// @Success      200   {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project/update/info [post]
func (cfg *ApiConfig) HandlerUpdateProjectInfo(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateProjectInfoParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nsDescription := sql.NullString{String: params.Description, Valid: true}

	project, err := cfg.DB.UpdateProjecInfo(r.Context(), database.UpdateProjecInfoParams{
		Name:        params.Name,
		Description: nsDescription,
		DataStatus:  params.DataStatus,
		UpdatedAt:   params.UpdatedAt,
		ID:          params.ID,
	})
	log.Println("updated project: ", project)
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerRemoveMemberWithUserId godoc
// @Summary      Remove a member from a project
// @Description  Remove a member from a project use user id
// @Tags         projects
// @Produce      json
// @Param        project  body ParametersRemoveMember  true  "Project and member Daten"  SchemaExample({"member_id": "uuid", "project_id": "uuid", "updated_at": "2026-07-19 12:21:10.561"})
// @Success      200  {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project/remove/member [put]
func (cfg *ApiConfig) HandlerRemoveMemberWithUserId(w http.ResponseWriter, r *http.Request) {
	var geoIdsFromUser []string
	var geoIDs []string

	decoder := json.NewDecoder(r.Body)
	params := ParametersRemoveMember{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	// remove user_id in projects.members
	project, err := cfg.DB.RemoveMemeberWithUserId(r.Context(), database.RemoveMemeberWithUserIdParams{
		Column3:   params.ProjectId,
		UpdatedAt: params.UpdatedAt,
		Column1:   params.MemberId,
	})
	log.Println("updated project remove member: ", project)
	// remove geo_ids in projects.geo_ids with user_id as creator
	uuidUserId, err := uuid.Parse(params.MemberId)
	geo_data, err := cfg.DB.GetGeoDataWithUserId(r.Context(), uuidUserId)
	for _, geo := range geo_data {
		geoIdsFromUser = append(geoIdsFromUser, geo.ID.String())
	}
	project_geoIds, err := cfg.DB.GetGeoDataFromProjectsWithId(r.Context(), params.ProjectId)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get project")
		return
	}
	for _, p_geo := range project_geoIds {
		if err := json.Unmarshal(p_geo.RawMessage, &geoIDs); err != nil {
			break
		}
	}
	for _, geoId := range geoIDs {
		for _, idFromUser := range geoIdsFromUser {
			if geoId == idFromUser {
				project, err := cfg.DB.RemoveGeoDataWithGeoDataId(r.Context(), database.RemoveGeoDataWithGeoDataIdParams{
					Column3:   params.ProjectId,
					UpdatedAt: params.UpdatedAt,
					Column1:   idFromUser,
				})
				log.Println("updated project remove geo_id: ", project)
				log.Println("updated project remove geo_id err: ", err)
				geoUuid, err := uuid.Parse(idFromUser)
				// remove project_id in geo_data.project_ids
				geo_data, err := cfg.DB.RemoveProjectIdInGeoData(r.Context(), database.RemoveProjectIdInGeoDataParams{
					Column3:   geoUuid,
					UpdatedAt: params.UpdatedAt,
					Column1:   params.ProjectId.String(),
				})
				log.Println("updated geo_data remove project_id: ", geo_data)
			}
		}
	}
	// Remove user_tables.project_id
	nullUUID := uuid.NullUUID{
		UUID:  params.ProjectId,
		Valid: true,
	}
	userTableId_with_projectId, err := cfg.DB.GetUserTablesWithProjectIdAndUserId(r.Context(), database.GetUserTablesWithProjectIdAndUserIdParams{
		ProjectID: nullUUID,
		UserID:    uuidUserId})
	for _, utId := range userTableId_with_projectId {
		user_table, err := cfg.DB.RemoveProjectFromUserTable(r.Context(), database.RemoveProjectFromUserTableParams{
			DataStatus: "merged",
			UpdatedAt:  params.UpdatedAt,
			ID:         utId,
		})
		log.Println("updated user_table: ", user_table)
		log.Println("updated user_table err: ", err)
	}
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerUpdateProjectGeoIds godoc
// @Summary      Update geo_ids in a project
// @Description  Update geo_ids in a project
// @Tags         projects
// @Produce      json
// @Param        project  body UpdateProjectGeoIdsParametersSwagger  true  "Project and geoIds Daten"  SchemaExample({"geo_ids": [], "id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project/geoids [put]
func (cfg *ApiConfig) HandlerUpdateProjectGeoIds(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateProjectGeoIdsParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	log.Printf("params.Properties: %s", string(params.GeoIds))

	project, err := cfg.DB.UpdateGeoDataIds(r.Context(), database.UpdateGeoDataIdsParams{
		Column1:    params.GeoIds,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerRemoveGeoIdsWithGeoDataId godoc
// @Summary      Remove a geo_id in a project
// @Description  Remove a geo_id in a project
// @Tags         projects
// @Produce      json
// @Param        project  body ParametersRemoveGeoId  true  "Project and geoId Daten"  SchemaExample({"geo_id": "uuid", "project_id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router       /projects/project/remove/geoid [put]
func (cfg *ApiConfig) HandlerRemoveGeoIdsWithGeoDataId(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := ParametersRemoveGeoId{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	project, err := cfg.DB.RemoveGeoDataWithGeoDataId(r.Context(), database.RemoveGeoDataWithGeoDataIdParams{
		Column3:   params.ProjectId,
		UpdatedAt: params.UpdatedAt,
		Column1:   params.GeoId,
	})
	log.Println("updated project remove geo_id: ", project)
	respondWithJson(w, http.StatusOK, databaseProjectToProject(project))
}

// HandlerGetOwnedAndSharedProjectsWithUserId godoc
// @Summary      Get owned and shared projects with user id
// @Description  Get owned and shared projects with user id
// @Tags         projects
// @Success      200  {array}   ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /projects/user/all/{user_id} [get]
func (cfg *ApiConfig) HandlerGetOwnedAndSharedProjectsWithUserId(w http.ResponseWriter, r *http.Request) {
	var projects_all []database.Project

	user_id := chi.URLParam(r, "user_id")
	log.Println("user_id: ", user_id)

	if user_id == "" {
		respondWithError(w, http.StatusBadRequest, "Id is required")
		return
	}
	idUUID, err := uuid.Parse(user_id)

	projects_owned, err := cfg.DB.GetProjectsWithUserId(r.Context(), idUUID)
	projects_all = append(projects_all, projects_owned...)

	projects_shared, err := cfg.DB.GetAllProjectsWithSharedFromAUser(r.Context(), user_id)
	projects_all = append(projects_all, projects_shared...)

	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get projects")
		return
	}
	respondWithJson(w, http.StatusOK, databaseProjectsToProjects(projects_all))
}
