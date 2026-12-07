package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

// HandlerGetAllGeoData godoc
// @Summary Get all geo data
// @Description Get all geo data
// @Tags geodata
// @Success      200   {array}  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata [get]
func (cfg *ApiConfig) HandlerGetAllGeoData(w http.ResponseWriter, r *http.Request) {
	geo_data, err := cfg.DB.GetAllGeoData(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get geo_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseGeoDataToGeoData(geo_data))
}

// HandlerInsertGeoData godoc
// @Summary      Create geodata
// @Description  Creates a new geodata.
// @Tags         geodata
// @Accept       json
// @Produce      json
// @Param        geodata  body  GeoDatadbGeoDataSwagger  true  "User Daten"  SchemaExample({"user_id": "uuid", "project_ids": [{"uuid1"}], "color": "#xxxx", "properties": [{}], "geometry_data": {"type": "Polygon", "coordinates": []}, "created_at": "2026-07-19 12:21:10.659","updated_at": "2026-07-19 12:21:10.659", "data_status": "pending"})
// @Success      200   {object}  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata [post]
func (cfg *ApiConfig) HandlerInsertGeoData(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := InsertGeoDataParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters for create geo data")
		return
	}
	nullRawMsgGeometryData := pqtype.NullRawMessage{
		RawMessage: params.GeometryData,
		Valid:      params.GeometryData != nil,
	}
	valid := false
	if params.Properties != nil {
		var v any
		if err := json.Unmarshal(params.Properties, &v); err == nil {
			// {} => ungültig, alles andere => gültig
			if m, ok := v.(map[string]any); ok {
				valid = len(m) > 0
			} else {
				// falls Array: valid = len(v.([]any)) > 0 etc.
				valid = true
			}
		}
	}
	nullRawMsgProperties := pqtype.NullRawMessage{
		RawMessage: params.Properties,
		Valid:      valid,
	}
	nullRawMsgProjectIds := pqtype.NullRawMessage{
		RawMessage: params.ProjectIds,
		Valid:      valid,
	}
	newGeoDataId := uuid.New()
	var m map[string]any
	// if nullRawMsgProperties.Valid {
	_ = json.Unmarshal(nullRawMsgProperties.RawMessage, &m)

	m["id"] = newGeoDataId.String()
	m["color"] = params.Color

	arr := []map[string]any{m}
	b, err := json.Marshal(arr)
	if err != nil {
	}

	nullRawMsgProperties.RawMessage = b
	nullRawMsgProperties.Valid = true
	// } else {
	// 	nullRawMsgProperties.RawMessage = []byte("[]")
	// }
	nsColor := sql.NullString{String: params.Color, Valid: true}

	geo_data, err := cfg.DB.CreateGeoData(r.Context(), database.CreateGeoDataParams{
		ID:           newGeoDataId,
		UserID:       params.UserID,
		ProjectIds:   nullRawMsgProjectIds,
		Properties:   nullRawMsgProperties,
		Color:        nsColor,
		GeometryData: nullRawMsgGeometryData,
		CreatedAt:    params.CreatedAt,
		UpdatedAt:    params.UpdatedAt,
		DataStatus:   params.DataStatus,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerUpdateGeoDataStatus godoc
// @Summary      Update geodata object status
// @Description  Returns the geodata information.
// @Tags         geodata
// @Produce      json
// @Param geodata body UpdateStatusParameters true "updata statue" SchemaExmaple({"id": "uuid", "data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/setDataStatus [put]
func (cfg *ApiConfig) HandlerUpdateGeoDataStatus(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateStatusParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	geo_data, err := cfg.DB.UpdateGeoDataStatus(r.Context(), database.UpdateGeoDataStatusParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerDeleteGeoDataWithId godoc
// @Summary Delete geo data with id
// @Description Delete geo data with id
// @Tags geodata
// @Accept json
// @Param geodata body DeleteParameters true "updata statue" SchemaExmaple({"data_status": "pending", "deleted_at":"2026-07-19 12:21:10.561"})
// @Success      200   {object}  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/remove/{id} [delete]
func (cfg *ApiConfig) HandlerDeleteGeoDataWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idUUID, errUUID := uuid.Parse(id)
	if errUUID != nil {
		log.Println(errUUID)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get geo_data with id")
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
	geo_data, err := cfg.DB.DeleteGeoDataWithId(r.Context(), database.DeleteGeoDataWithIdParams{
		DeletedAt:  ns,
		DataStatus: params.DataStatus,
		ID:         idUUID,
	})
	propertiesFromGeoData, err := cfg.DB.GetGeoDataWithId(r.Context(), idUUID)
	p := propertiesFromGeoData.Properties
	if !p.Valid {
		return
	}
	var props []map[string]any
	if err := json.Unmarshal(p.RawMessage, &props); err != nil {
		return
	}

	for i, item := range props {
		if i == 0 {
			continue
		}
		tableID, ok := item["table_id"].(string)
		if !ok {
			continue
		}
		columnID, ok := item["column_id"].(string)
		if !ok {
			continue
		}
		uuidClean := strings.ReplaceAll(tableID, "-", "")
		tableName := "user_table_" + uuidClean
		query := fmt.Sprintf(
			"UPDATE %s SET geo_data_id = NULL WHERE id = $1",
			tableName,
		)

		transaktion, tErr := cfg.RawDB.Begin()
		if tErr != nil {
			log.Fatal(tErr)
		}
		_, errCreate := transaktion.Exec(query, columnID)

		errCommit := transaktion.Commit()
		log.Println("errCreate in geo_data delete: ", errCreate)
		log.Println("errCommit in geo_data delete: ", errCommit)
	}
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerGetGeoDataWithUserId godoc
// @Summary Get geo data with user id
// @Description Get geo data with user id
// @Tags geodata
// @Success      200   {array}  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/user/{user_id} [get]
func (cfg *ApiConfig) HandlerGetGeoDataWithUserId(w http.ResponseWriter, r *http.Request) {
	userId := chi.URLParam(r, "user_id")
	if userId == "" {
		respondWithError(w, http.StatusBadRequest, "userId is required")
		return
	}
	parsed, err := uuid.Parse(userId)
	if err != nil {
		return
	}
	// nullUUID := uuid.NullUUID{
	// 	UUID:  parsed,
	// 	Valid: true,
	// }
	geo_data, err := cfg.DB.GetGeoDataWithUserId(r.Context(), parsed)
	respondWithJson(w, http.StatusOK, databaseGeoDataToGeoData(geo_data))
}

// HandlerUpdateGeoDataProperties godoc
// @Summary      Update properties
// @Description  Update properties
// @Tags         geodata
// @Produce      json
// @Param geodata body UpdateGeoDataPropertiesParametersSwagger true "updata statue" SchemaExmaple({"properties": [{"id": "uuid", "table_id": "uuid", "column_id": "uuid"}], "id": "uuid", data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/update/properties [put]
func (cfg *ApiConfig) HandlerUpdateGeoDataProperties(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateGeoDataPropertiesParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	log.Printf("params.Properties: %s", string(params.Properties))

	geo_data, err := cfg.DB.UpdateGeoDataProperties(r.Context(), database.UpdateGeoDataPropertiesParams{
		Column1:    params.Properties,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerUpdateGeoDataColor godoc
// @Summary      Update color
// @Description  Update color with geo_data.id
// @Tags         geodata
// @Produce      json
// @Param geodata body UpdateGeoDataColorParameters true "updata statue" SchemaExmaple({"color": "#xxxx", "id": "uuid", data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/update/color [put]
func (cfg *ApiConfig) HandlerUpdateGeoDataColor(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	params := UpdateGeoDataColorParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nsColor := sql.NullString{String: params.Color, Valid: true}

	geo_data, err := cfg.DB.UpdateGeoDataColor(r.Context(), database.UpdateGeoDataColorParams{
		Color:      nsColor,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	log.Println("geo_data: ", geo_data)
	geo_data_properties, err := cfg.DB.UpdateGeoDataColorInProperties(r.Context(), database.UpdateGeoDataColorInPropertiesParams{
		Column1:    params.Color,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data_properties))
}

// HandlerRemoveColumnInGeoDataProperties godoc
// @Summary      Remove a column element
// @Description  Remove a column element in geodata.properties with column_id
// @Tags         geodata
// @Produce      json
// @Param geodata body RemoveColumnInGeoDataPropertiesParameters true "updata statue" SchemaExmaple({"column_id": "uuid", "geo_data_id": "uuid", "table_id": "uuid", data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/properties/remove [put]
func (cfg *ApiConfig) HandlerRemoveColumnInGeoDataProperties(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := RemoveColumnInGeoDataPropertiesParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	geo_data, err := cfg.DB.RemoveColumnInGeoDataProperties(r.Context(), database.RemoveColumnInGeoDataPropertiesParams{
		ColumnID:   params.ColumnId,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		GeoDataID:  params.GeoDataId,
	})
	log.Println("geo_data: ", geo_data)
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerGetGeoDataWithId godoc
// @Summary Get geo data with id
// @Description Get geo data with id
// @Tags geodata
// @Success      200   object  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/{geo_id} [get]
func (cfg *ApiConfig) HandlerGetGeoDataWithId(w http.ResponseWriter, r *http.Request) {
	geoId := chi.URLParam(r, "geo_id")
	if geoId == "" {
		respondWithError(w, http.StatusBadRequest, "geoId is required")
		return
	}
	parsed, err := uuid.Parse(geoId)
	if err != nil {
		return
	}
	geo_data, err := cfg.DB.GetGeoDataWithId(r.Context(), parsed)
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerUpdateProjectIdsInGeoData godoc
// @Summary      Add a project in geo_data
// @Description  Add a project in geo_data with project_id
// @Tags         geodata
// @Produce      json
// @Param geodata body UpdateProjectIdsInGeoDataParametersSwagger true "add project in geo_data" SchemaExmaple({"project_ids": [], "id": "uuid", data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  object   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/update/projectids [put]
func (cfg *ApiConfig) HandlerUpdateProjectIdsInGeoData(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateProjectIdsInGeoDataParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	log.Printf("params.Properties: %s", string(params.ProjectIds))

	geo_data, err := cfg.DB.AddProjectIdInGeoData(r.Context(), database.AddProjectIdInGeoDataParams{
		Column1:    params.ProjectIds,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerRemoveProjectIdInGeoData godoc
// @Summary      Remove a project in geo_data
// @Description  Remove a project in geo_data with project_id
// @Tags         geodata
// @Produce      json
// @Param geodata body ParametersRemoveProjectId true "add project in geo_data" SchemaExmaple({"project_id": [], "geo_id": "uuid", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/remove/projectid [put]
func (cfg *ApiConfig) HandlerRemoveProjectIdInGeoData(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := ParametersRemoveProjectId{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	geo_data, err := cfg.DB.RemoveProjectIdInGeoData(r.Context(), database.RemoveProjectIdInGeoDataParams{
		Column3:   params.GeoId,
		UpdatedAt: params.UpdatedAt,
		Column1:   params.ProjectId,
	})
	log.Println("updated geo_data remove project_id: ", geo_data)
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}
func (cfg *ApiConfig) fetchGeoData(userId string, w http.ResponseWriter, r *http.Request) []string {
	var ids []string
	var newIDs []string
	seen := make(map[string]struct{})
	userIdUUID, err := uuid.Parse(userId)
	if err != nil {
	}
	geo_data_owned, err := cfg.DB.GetGeoDataWithUserId(r.Context(), userIdUUID)
	for _, geo := range geo_data_owned {
		seen[geo.ID.String()] = struct{}{}
		ids = append(ids, geo.ID.String())
	}
	geo_data_as_members, err := cfg.DB.GetGeoDataInfoFromProjectsWithShared(r.Context(), userId)
	for _, geo := range geo_data_as_members {
		if err := json.Unmarshal(geo.RawMessage, &newIDs); err != nil {
			continue
		}
		for _, id := range newIDs {
			if _, exists := seen[id]; exists {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	geo_data_shared_from_members, err := cfg.DB.GetGeoDataFromProjectsWithCreatorId(r.Context(), userIdUUID)
	for _, geo := range geo_data_shared_from_members {
		if err := json.Unmarshal(geo.RawMessage, &newIDs); err != nil {
			continue
		}
		for _, id := range newIDs {
			if _, exists := seen[id]; exists {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

// HandlerGetOwnedAndSharedGeoDataWithUserId godoc
// @Summary Get created and shared geo data with user id
// @Description Get created and shared geo data with user id
// @Tags geodata
// @Success      200   {array}  GeoDatadbGeoDataSwagger
// @Failure      500
// @Router       /geodata/user/all/{user_id} [get]
func (cfg *ApiConfig) HandlerGetOwnedAndSharedGeoDataWithUserId(w http.ResponseWriter, r *http.Request) {
	var geo_data_all []database.GeoDatum

	userId := chi.URLParam(r, "user_id")
	if userId == "" {
		respondWithError(w, http.StatusBadRequest, "userId is required")
		return
	}

	ids := cfg.fetchGeoData(userId, w, r)
	for _, id := range ids {
		idUuid, err := uuid.Parse(id)
		if err != nil {
			return
		}
		geo_data, err := cfg.DB.GetGeoDataWithId(r.Context(), idUuid)
		geo_data_all = append(geo_data_all, geo_data)
	}
	respondWithJson(w, http.StatusOK, databaseGeoDataToGeoData(geo_data_all))
}
