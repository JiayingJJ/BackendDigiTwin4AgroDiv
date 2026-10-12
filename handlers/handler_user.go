package handlers

import (
	"encoding/json"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"log"
	"net/http"
	"time"
)

// HandlerGetAllUsers godoc
// @Summary      Retrieve all users
// @Description  Returns all users
// @Tags         users
// @Produce      json
// @Success      200  {array}   UserdbUserSwagger
// @Failure      500
// @Router       /users [get]
func (cfg *ApiConfig) HandlerGetAllUsers(w http.ResponseWriter, r *http.Request) {

	users_data, err := cfg.DB.GetAllUsers(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get users_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUsersToUsers(users_data))
}

// HandlerCreateUser godoc
// @Summary      Create User
// @Description  Creates a new user.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        users  body  object  true  "User Daten"  SchemaExample({"name": "Mustermann", "email": "max@example.com", "created_at": "2026-07-19 12:21:10.561", "updated_at": "2026-07-19 12:21:10.659", "data_status": "pending"})
// @Success      200   {object}  UserdbUserSwagger
// @Failure      500   {object}  map[string]string
// @Router       /user [post]
func (cfg *ApiConfig) HandlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name       string    `json:"name"`
		Email      string    `json:"email"`
		CreatedAt  time.Time `json:"created_at"`
		UpdatedAt  time.Time `json:"updated_at"`
		DataStatus string    `json:"data_status"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	checkDuplicateEmail, errDuplicate := cfg.DB.CheckEmail(r.Context(), params.Email)
	if checkDuplicateEmail[0] != 0 {
		log.Println("checkDuplicateEmail: ", checkDuplicateEmail)
		log.Println("errDuplicate: ", errDuplicate)
		respondWithError(w, http.StatusInternalServerError, "User Email already exists")
		return
	}
	user, err := cfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:         uuid.New(),
		Name:       params.Name,
		Email:      params.Email,
		CreatedAt:  params.CreatedAt,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
	})
	log.Println(params)
	log.Println(user)
	respondWithJson(w, http.StatusOK, databaseUserToUser(user))
}

// HandlerGetUserWithEmail godoc
// @Summary      Get user with Email
// @Description  Returns the user information.
// @Tags         users
// @Produce      json
// @Success      200  {object}   UserdbUserSwagger
// @Failure      500  {object}  map[string]string
// @Router       /user/email/{email} [get]
func (cfg *ApiConfig) HandlerGetUserWithEmail(w http.ResponseWriter, r *http.Request) {
	email := chi.URLParam(r, "email")

	if email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required")
		return
	}
	user_data, err := cfg.DB.GetUserWithEmail(r.Context(), email)

	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserToUser(user_data))
}

// HandlerGetUserWithId godoc
// @Summary      Get user with id
// @Description  Returns the user information.
// @Tags         users
// @Produce      json
// @Success      200  {object}   UserdbUserSwagger
// @Failure      500
// @Router       /user/id/{id} [get]
func (cfg *ApiConfig) HandlerGetUserWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if id == "" {
		respondWithError(w, http.StatusBadRequest, "Id is required")
		return
	}
	userIdUUID, err := uuid.Parse(id)
	user_data, err := cfg.DB.GetUserWithId(r.Context(), userIdUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserToUser(user_data))
}

// HandlerUpdateUserStatus godoc
// @Summary      Update user object status
// @Description  Returns the user information.
// @Tags         users
// @Produce      json
// @Param users body object true "updata statue" SchemaExmaple({"id": "uuid", "data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200  {object}   UserdbUserSwagger
// @Failure      500
// @Router       /user/setDataStatus [put]
func (cfg *ApiConfig) HandlerUpdateUserStatus(w http.ResponseWriter, r *http.Request) {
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
	user, err := cfg.DB.UpdateUserStatus(r.Context(), database.UpdateUserStatusParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user: ", user)
	respondWithJson(w, http.StatusOK, databaseUserToUser(user))
}
