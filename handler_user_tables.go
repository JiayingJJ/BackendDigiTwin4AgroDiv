package main

import (
	"encoding/json"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerGetUserTables(w http.ResponseWriter, r *http.Request) {

	user_tables_data, err := cfg.DB.GetAllUserTables(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}
	respondWithJson(w, http.StatusOK, user_tables_data)
}
func (cfg *apiConfig) handlerCreateUserTable(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		UserID uuid.UUID `json:"user_id"`
		Name  string `json:"name"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user_table, err := cfg.DB.CreateUserTable(r.Context(), database.CreateUserTableParams{
		ID:    uuid.New(),
		UserID: params.UserID,
		Name:  params.Name,
	})
	log.Println(params)
	respondWithJson(w, http.StatusOK, user_table)
}