package main

import (
	"encoding/json"
	"fmt"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerGetAllUsers(w http.ResponseWriter, r *http.Request) {

	users_data, err := cfg.DB.GetAllUsers(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get users_data")
		return
	}
	respondWithJson(w, http.StatusOK, users_data)
}
func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}
	
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	user, err := cfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:   uuid.New(),
		Name: params.Name,
	})
	log.Println(params)
	log.Println(user)
	// Einfach loggen statt Debugger-Watch
	fmt.Printf("User: %+v\n", user)
	fmt.Printf("Name: %q\n", user.Name)
	respondWithJson(w, http.StatusOK, user)
}
