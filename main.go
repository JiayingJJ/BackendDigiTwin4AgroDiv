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

type apiConfig struct {
	DB    *database.Queries
	RawDB *sql.DB
}

func main() {
	// http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	// http.ListenAndServe(":9090", nil)

	fmt.Printf("Hello, Hello")
	godotenv.Load(".env")
	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("PORT is not found in the enviroment")
	}
	fmt.Printf("Port: %v\n ", portString)
	dbURL := os.Getenv("DB_URL")
	conn, err := sql.Open("postgres", dbURL)
	apiCfg := apiConfig{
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

	v1Router.Get("/healthz", handlerReadiness)

	v1Router.Get("/users", apiCfg.handlerGetAllUsers)
	v1Router.Post("/user", apiCfg.handlerCreateUser)
	v1Router.Get("/user/email/{email}", apiCfg.handlerGetUserWithEmail)
	v1Router.Get("/user/id/{id}", apiCfg.handlerGetUserWithId)

	v1Router.Get("/usertables", apiCfg.handlerGetUserTables)
	v1Router.Get("/usertables/{user_id}", apiCfg.handlerGetUserTablesWithUserId)
	v1Router.Post("/usertable", apiCfg.handlerCreateUserTable)
	v1Router.Post("/usertable/addColumn/{tableId}", apiCfg.handlerPostUserColumns)
	// ein neue column hinzufügen
	v1Router.Put("/usertable/addColumn/{tableId}", apiCfg.handlerPutNewUserColumns)
	// ein existierende column ändern
	v1Router.Put("/usertable/updateColumn/{tableId}", apiCfg.handlerUpdateUserColumns)
	// ein existierende column löschen
	v1Router.Delete("/usertable/removeColumn/{tableId}", apiCfg.handlerRemoveUserColumns)

	v1Router.Get("/usertable/{table_id}/columns", apiCfg.handlerGetColumnsWithTableId)

	v1Router.Post("/usertable/columns/addValue", apiCfg.handlerInsertValueInUserTableWithId)
	v1Router.Put("/usertable/column/setDataStatus", apiCfg.handlerUserTableColumnSetDataStatus)
	v1Router.Put("/usertable/table/setDataStatus", apiCfg.handlerUpdateUserTableStatus)

	v1Router.Post("/usertable/delete/{table_id}", apiCfg.handlerDeleteTableWithId)

	v1Router.Get("/usertable/{table_id}/column/{id}", apiCfg.handlerGetTableDataWithId)
	v1Router.Get("/usertable/{table_id}/column", apiCfg.handlerGetAllTableData)

	v1Router.Get("/geodata", apiCfg.handlerGetAllGeoData)
	v1Router.Post("/geodata", apiCfg.handlerInsertGeoData)
	v1Router.Get("/geodata/column/{id}", apiCfg.handlerGetGeoDataWithUserColumnId)
	v1Router.Get("/geodata/tables/{table_id}", apiCfg.handlerGetAllGeoDataWithTableId)
	v1Router.Put("/geodata/setDataStatus", apiCfg.handlerUpdateGeoDataStatus)

	v1Router.Get("/api/data/{user_id}", apiCfg.handlerGetInfosWithUserId)

	v1Router.Post("/api/update/data", apiCfg.handlerUpdateData)

	router.Mount("/", v1Router)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	log.Printf("Server starting on port %v\n", portString)
	log.Printf("Server connection %v\n", conn)

	log.Fatal(srv.ListenAndServe())
}
