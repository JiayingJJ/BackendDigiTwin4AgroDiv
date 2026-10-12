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
	"time"
)

// HandlerGetAllGeoData godoc
// @Summary Get all geo data
// @Description Get all geo data
// @Tags geodata
// @Accept json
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

func (cfg *ApiConfig) HandlerInsertGeoData(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		UserID       uuid.UUID       `json:"user_id"`
		Color        string          `json:"color"`
		Properties   json.RawMessage `json:"properties"`
		GeometryData json.RawMessage `json:"geometry_data"`
		CreatedAt    time.Time       `json:"created_at"`
		UpdatedAt    time.Time       `json:"updated_at"`
		DataStatus   string          `json:"data_status"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
		Properties:   nullRawMsgProperties,
		Color:        nsColor,
		GeometryData: nullRawMsgGeometryData,
		CreatedAt:    params.CreatedAt,
		UpdatedAt:    params.UpdatedAt,
		DataStatus:   params.DataStatus,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

func (cfg *ApiConfig) HandlerUpdateGeoDataStatus(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ID         uuid.UUID `json:"id"`
		DataStatus string    `json:"data_status"`
		UpdatedAt  time.Time `json:"updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
func (cfg *ApiConfig) HandlerDeleteGeoDataWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idUUID, errUUID := uuid.Parse(id)
	if errUUID != nil {
		log.Println(errUUID)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get geo_data with id")
		return
	}

	type parameters struct {
		DeletedAt  time.Time `json:"deleted_at"`
		DataStatus string    `json:"data_status"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

// HandlerGetGeoDataWithUserId godoc
// @Summary Get geo data with user id
// @Description Get geo data with user id
// @Tags geodata
// @Accept json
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
func (cfg *ApiConfig) HandlerUpdateGeoDataProperties(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Properties json.RawMessage `json:"properties"`
		UpdatedAt  time.Time       `json:"updated_at"`
		DataStatus string          `json:"data_status"`
		ID         uuid.UUID       `json:"id"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
func (cfg *ApiConfig) HandlerUpdateGeoDataColor(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Color      string    `json:"color"`
		UpdatedAt  time.Time `json:"updated_at"`
		DataStatus string    `json:"data_status"`
		ID         uuid.UUID `json:"id"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
	log.Printf("geo_data: %s", geo_data)
	geo_data_properties, err := cfg.DB.UpdateGeoDataColorInProperties(r.Context(), database.UpdateGeoDataColorInPropertiesParams{
		Column1:    params.Color,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
		ID:         params.ID,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data_properties))
}
func (cfg *ApiConfig) HandlerRemoveColumnInGeoDataProperties(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ColumnId   uuid.UUID `json:"column_id"`
		GeoDataId  uuid.UUID `json:"geo_data_id"`
		TableID    uuid.UUID `json:"table_id"`
		DeletedAt  time.Time `json:"deleted_at"`
		DataStatus string    `json:"data_status"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	geo_data, err := cfg.DB.RemoveColumnInGeoDataProperties(r.Context(), database.RemoveColumnInGeoDataPropertiesParams{
		ColumnID:   params.ColumnId,
		UpdatedAt:  params.DeletedAt,
		DataStatus: params.DataStatus,
		GeoDataID:  params.GeoDataId,
	})
	log.Println("geo_data: ", geo_data)
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}
