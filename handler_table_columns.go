package main

import (
	// "encoding/json"
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerGetTableColumns(w http.ResponseWriter, r *http.Request) {
	table_columns_data, err := cfg.DB.GetAllTABLECOLUMNS(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}
	respondWithJson(w, http.StatusOK, table_columns_data)
}

func (cfg *apiConfig) handlerGetTableColumnsWithTableId(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")
		log.Println(table_id)

	tableUUID, err := uuid.Parse(table_id)
		log.Println(tableUUID)
		log.Println("err: ", err)

	if table_id == "" {
		http.Error(w, "invalid table_id: not a valid UUID", http.StatusBadRequest)
		respondWithError(w, http.StatusBadRequest, "invalid table_id: not a valid UUID")
		return
	}

	table_columns_data, err := cfg.DB.GetColumnsWithTableId(r.Context(), tableUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}
	respondWithJson(w, http.StatusOK, table_columns_data)
}
