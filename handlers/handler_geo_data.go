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
		TableID      uuid.NullUUID   `json:"table_id"`
		ColumnID     uuid.NullUUID   `json:"column_id"`
		UserID       uuid.NullUUID   `json:"user_id"`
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
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nullRawMsgGeometryData := pqtype.NullRawMessage{
		RawMessage: params.GeometryData,
		Valid:      params.GeometryData != nil,
	}
	nullRawMsgProperties := pqtype.NullRawMessage{
		RawMessage: params.Properties,
		Valid:      params.Properties != nil,
	}
	geo_data, err := cfg.DB.CreateGeoData(r.Context(), database.CreateGeoDataParams{
		ID:           uuid.New(),
		TableID:      params.TableID,
		ColumnID:     params.ColumnID,
		UserID:       params.UserID,
		Properties:   nullRawMsgProperties,
		GeometryData: nullRawMsgGeometryData,
		CreatedAt:    params.CreatedAt,
		UpdatedAt:    params.UpdatedAt,
		DataStatus:   params.DataStatus,
	})
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}

func (cfg *ApiConfig) HandlerGetGeoDataWithUserColumnId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "id is required")
		return
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return
	}
	nullUUID := uuid.NullUUID{
		UUID:  parsed,
		Valid: true,
	}
	geo_data, err := cfg.DB.GetGeoDataWithUserColumnId(r.Context(), nullUUID)
	respondWithJson(w, http.StatusOK, databaseGeoDateToGeoDate(geo_data))
}
func (cfg *ApiConfig) HandlerGetAllGeoDataWithTableId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "table_id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "id is required")
		return
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return
	}
	nullUUID := uuid.NullUUID{
		UUID:  parsed,
		Valid: true,
	}
	geo_data, err := cfg.DB.GetAllGeoDataWithTableId(r.Context(), nullUUID)
	respondWithJson(w, http.StatusOK, databaseGeoDataToGeoData(geo_data))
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
	log.Println("updated user_table: ", geo_data)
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
	nullUUID := uuid.NullUUID{
		UUID:  parsed,
		Valid: true,
	}
	geo_data, err := cfg.DB.GetGeoDataWithUserId(r.Context(), nullUUID)
	respondWithJson(w, http.StatusOK, databaseGeoDataToGeoData(geo_data))
}