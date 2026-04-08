package main

import (
	"encoding/json"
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
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	checkDuplicateEmail, errDuplicate := cfg.DB.CheckEmail(r.Context(), params.Email)
	if(checkDuplicateEmail[0] != 0){
	log.Println("checkDuplicateEmail: ",checkDuplicateEmail)
	log.Println("errDuplicate: ",errDuplicate)
	respondWithError(w, http.StatusInternalServerError, "User Email already exists")
	return
	}
	user, err := cfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:    uuid.New(),
		Name:  params.Name,
		Email: params.Email,
	})
	log.Println(params)
	log.Println(user)
	respondWithJson(w, http.StatusOK, user)
}
