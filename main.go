package main

// @title           BEDigiTwin4AgroDiv API
// @version         1.0
// @description     API Beschreibung
// @host            localhost:9090
// @BasePath        /

import (
	"database/sql"
	"fmt"
	_ "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/docs"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/handlers"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"os"
)

func main() {
	// http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	// http.ListenAndServe(":9090", nil)
	godotenv.Load(".env")
	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("PORT is not found in the enviroment")
	}
	fmt.Printf("Port: %v\n ", portString)
	dbURL := os.Getenv("DB_URL")
	conn, err := sql.Open("postgres", dbURL)
	apiCfg := handlers.ApiConfig{
		DB:    database.New(conn),
		RawDB: conn,
	}
	if err != nil {
		log.Fatal("Can't connect to database: ", err)
	}
	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	v1Router := chi.NewRouter()
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	v1Router.Get("/healthz", handlers.HandlerReadiness)

	v1Router.Get("/users", apiCfg.HandlerGetAllUsers)
	v1Router.Post("/user", apiCfg.HandlerCreateUser)
	v1Router.Get("/user/email/{email}", apiCfg.HandlerGetUserWithEmail)
	v1Router.Get("/user/id/{id}", apiCfg.HandlerGetUserWithId)
	v1Router.Put("/user/setDataStatus", apiCfg.HandlerUpdateUserStatus)

	v1Router.Get("/usertables", apiCfg.HandlerGetUserTables)
	v1Router.Get("/usertables/user/{user_id}", apiCfg.HandlerGetUserTablesWithUserId)
	v1Router.Post("/usertable", apiCfg.HandlerCreateUserTable)
	v1Router.Post("/usertable/addColumn/{tableId}", apiCfg.HandlerPostUserColumns)
	// ein neue column hinzufügen
	v1Router.Put("/usertable/addColumn/{tableId}", apiCfg.HandlerPutNewUserColumns)
	// ein existierende column ändern
	v1Router.Put("/usertable/updateColumn/{tableId}", apiCfg.HandlerUpdateUserColumns)
	// ein existierende column löschen
	v1Router.Delete("/usertable/removeColumn/{tableId}", apiCfg.HandlerRemoveUserColumns)

	v1Router.Get("/usertable/{table_id}/columns", apiCfg.HandlerGetUserTablesWithId)

	v1Router.Post("/usertable/columns/addValue", apiCfg.HandlerInsertValueInUserTableWithId)
	v1Router.Post("/usertable/columns/updateValue", apiCfg.HandlerUpdateValueInUserTableWithId)
	v1Router.Put("/usertable/column/setDataStatus", apiCfg.HandlerUserTableColumnSetDataStatus)
	v1Router.Put("/usertable/table/setDataStatus", apiCfg.HandlerUpdateUserTableStatus)
	v1Router.Delete("/usertablesid/remove", apiCfg.HandlerDeleteUserTableIdWithId)
	v1Router.Get("/usertables/project/{project_id}", apiCfg.HandlerGetUserTablesWithProjectId)
	v1Router.Put("/usertable/table/project", apiCfg.HandlerProjectIdInUserTable)
	v1Router.Delete("/usertable/table/project/setnull", apiCfg.HandlerRemoveProjectInUserTable)

	v1Router.Delete("/usertable/{table_id}", apiCfg.HandlerDeleteTableWithId)

	v1Router.Get("/usertable/{table_id}/column/{id}", apiCfg.HandlerGetTableDataWithId)
	v1Router.Get("/usertable/{table_id}/column", apiCfg.HandlerGetAllTableData)
	
	v1Router.Post("/usertable/{table_id}/column/geodata", apiCfg.HandlerUpdateGeoDataIdInUserTableWithId)
	v1Router.Get("/usertables/user/all/{user_id}", apiCfg.HandlerGetOwnedAndSharedUserTablesWithUserId)
	
	v1Router.Get("/geodata", apiCfg.HandlerGetAllGeoData)
	v1Router.Post("/geodata", apiCfg.HandlerInsertGeoData)
	v1Router.Get("/geodata/user/{user_id}", apiCfg.HandlerGetGeoDataWithUserId)
	v1Router.Get("/geodata/{geo_id}", apiCfg.HandlerGetGeoDataWithId)
	v1Router.Get("/geodata/user/all/{user_id}", apiCfg.HandlerGetOwnedAndSharedGeoDataWithUserId)

	v1Router.Put("/geodata/setDataStatus", apiCfg.HandlerUpdateGeoDataStatus)
	v1Router.Delete("/geodata/remove/{id}", apiCfg.HandlerDeleteGeoDataWithId)
	v1Router.Put("/geodata/update/properties", apiCfg.HandlerUpdateGeoDataProperties)
	v1Router.Put("/geodata/update/color", apiCfg.HandlerUpdateGeoDataColor)
	v1Router.Put("/geodata/properties/remove", apiCfg.HandlerRemoveColumnInGeoDataProperties)
	v1Router.Put("/geodata/update/projectids", apiCfg.HandlerUpdateProjectIdsInGeoData)
	v1Router.Put("/geodata/remove/projectid", apiCfg.HandlerRemoveProjectIdInGeoData)

	v1Router.Get("/projects", apiCfg.HandlerGetAllProjects)
	v1Router.Post("/projects/project", apiCfg.HandlerCreateProjects)
	v1Router.Delete("/projects/remove/project/{id}", apiCfg.HandlerDeleteProjectWithId)
	v1Router.Get("/projects/project/{id}", apiCfg.HandlerGetProjectWithId)
	v1Router.Get("/projects/{creator_id}", apiCfg.HandlerGetProjectWithCreatorId)
	v1Router.Put("/projects/project/setDataStatus", apiCfg.HandlerUpdateProjectStatus)
	v1Router.Put("/projects/project/members", apiCfg.HandlerUpdateProjectMembers)
	v1Router.Put("/projects/project/remove/member", apiCfg.HandlerRemoveMemberWithUserId)
	v1Router.Get("/projects/shared/{user_id}", apiCfg.HandlerGetAllProjectsWithSharedFromAUser)
	v1Router.Post("/projects/project/update/info", apiCfg.HandlerUpdateProjectInfo)
	v1Router.Put("/projects/project/geoids", apiCfg.HandlerUpdateProjectGeoIds)
	v1Router.Put("/projects/project/remove/geoid", apiCfg.HandlerRemoveGeoIdsWithGeoDataId)
	v1Router.Get("/projects/user/all/{user_id}", apiCfg.HandlerGetOwnedAndSharedProjectsWithUserId)

	v1Router.Get("/api/data/{user_id}", apiCfg.HandlerGetInfosWithUserId)
	v1Router.Post("/api/update/data", apiCfg.HandlerUpdateData)

	v1Router.Post("/api/upload/{user_id}/{file_name}", apiCfg.HandlerUpdateFile)
	v1Router.Post("/api/download", apiCfg.HandlerGetFile)


	v1Router.Post("/report/{user_table_id}", apiCfg.HandlerGetDataReport)

	router.Mount("/", v1Router)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	log.Printf("Server starting on port %v\n", portString)
	log.Printf("Server connection %v\n", conn)

	log.Fatal(srv.ListenAndServe())
}
