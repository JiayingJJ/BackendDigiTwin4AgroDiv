package main

import (
	"encoding/json"
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"log"
	"net/http"

	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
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

func (cfg *apiConfig) handlerCreateTableColumns(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		TableID uuid.UUID `json:"table_id"`
		Columns json.RawMessage `json:"columns"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	table_columns, err := cfg.DB.CreateColumns(r.Context(), database.CreateColumnsParams{
		TableID: params.TableID,
		Columns: params.Columns,
	})
	
	log.Println("err: ", err)
	log.Println("table_columns: ", table_columns)
	respondWithJson(w, http.StatusOK, table_columns)
}