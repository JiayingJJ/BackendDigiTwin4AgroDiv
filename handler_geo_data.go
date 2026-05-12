package main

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

func (cfg *apiConfig) handlerGetAllGeoData(w http.ResponseWriter, r *http.Request) {
	geo_data, err := cfg.DB.GetAllGeoData(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get geo_data")
		return
	}
	respondWithJson(w, http.StatusOK, geo_data)
}

func (cfg *apiConfig) handlerInsertGeoData(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		TableID      uuid.NullUUID   `json:"table_id"`
		Properties   uuid.NullUUID   `json:"properties"`
		GeometryData json.RawMessage `json:"geometry_data"`
		CreatedAt    string          `json:"created_at"`
		UpdatedAt    string          `json:"updated_at"`
		DataStatus   string          `json:"data_status"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	ns := sql.NullString{String: params.DataStatus, Valid: true}
	nullRawMsg := pqtype.NullRawMessage{
		RawMessage: params.GeometryData,
		Valid:      params.GeometryData != nil,
	}
	geo_data, err := cfg.DB.CreateGeoData(r.Context(), database.CreateGeoDataParams{
		ID:           uuid.New(),
		TableID:      params.TableID,
		Properties:   params.Properties,
		GeometryData: nullRawMsg,
		CreatedAt:    params.CreatedAt,
		UpdatedAt:    params.UpdatedAt,
		DataStatus:   ns,
	})
	respondWithJson(w, http.StatusOK, geo_data)
}

func (cfg *apiConfig) handlerGetGeoDataWithUserColumnId(w http.ResponseWriter, r *http.Request) {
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
	respondWithJson(w, http.StatusOK, geo_data)
}
func (cfg *apiConfig) handlerGetAllGeoDataWithTableId(w http.ResponseWriter, r *http.Request) {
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
	respondWithJson(w, http.StatusOK, geo_data)
}
