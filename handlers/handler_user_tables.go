package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"log"
	"net/http"
	"regexp"
	"strings"
)

func mapToSQLType(jsonType string) string {
	switch jsonType {
	case "text":
		return "TEXT"
	case "select":
		return "TEXT"
	case "radio":
		return "TEXT"
	case "integer":
		return "INTEGER NULL"
	case "real":
		return "REAL NULL"
	case "timestamp":
		return "TIMESTAMP"
	case "boolean":
		return "BOOLEAN"
	default:
		return "TEXT"
	}
}
func sanitizeColumnName(name string) string {
	result := strings.ToLower(name)
	result = strings.ReplaceAll(result, " ", "_")
	reg := regexp.MustCompile(`[^a-z0-9_]`)
	result = reg.ReplaceAllString(result, "")
	return result
}

func (cfg *ApiConfig) existsDatabase(dbName string) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'public' AND table_name = $1
    )`
	log.Println("query: ", query)
	var exists bool
	err := cfg.RawDB.QueryRow(query, dbName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("Error for check exist: %w", err)
	}
	return exists, nil
}

func (cfg *ApiConfig) getExistingColumns(tableName string) (map[string]bool, error) {
	query := `
        SELECT column_name 
        FROM information_schema.columns 
        WHERE table_name = $1
    `
	rows, err := cfg.RawDB.Query(query, tableName)
	if err != nil {
		return nil, fmt.Errorf("Error for get all the columns: %w", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			return nil, err
		}
		columns[colName] = true
	}
	log.Println("columns: ", columns)
	return columns, nil
}
func (cfg *ApiConfig) addNewColumn(tableName string, userColumns json.RawMessage) string {
	var columns []ColumnDef
	log.Println("userColumns: ", userColumns)
	if len(userColumns) > 0 && string(userColumns) != "null" {
		err := json.Unmarshal(userColumns, &columns)
		if err != nil {
			log.Fatalln("Error parsing the columns: ", err)
		}
	}
	log.Println("columns after ummarshal: ", columns)
	// existingColumns, err := cfg.getExistingColumns(tableName)
	// if err != nil {
	// 	log.Fatalf("Error for get existed columns: %w", err)
	// }
	var alterQuery string
	for _, col := range columns {
		safeColName := sanitizeColumnName(col.Name)
		sqlType := mapToSQLType(col.Type)
		log.Println("safeColName: ", safeColName)
		// if _, exists := existingColumns[safeColName]; !exists {
		alterQuery = fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s %s",
			tableName,
			safeColName,
			sqlType,
		)
		_, err := cfg.RawDB.Exec(alterQuery)
		if err != nil {
			log.Fatalf("Error for add new column '%s': %w", safeColName, err)
		}
		// }
		log.Println("alterQuery: ", alterQuery)
	}
	return alterQuery
}

func (cfg *ApiConfig) updateColumn(tableName string, userColumns json.RawMessage) string {
	var columns []ColumnUpdate
	log.Println("userColumns: ", userColumns)
	if len(userColumns) > 0 && string(userColumns) != "null" {
		err := json.Unmarshal(userColumns, &columns)
		if err != nil {
			log.Fatalf("Error parsing the columns: %w", err)
		}
	}
	log.Println("columns after ummarshal: ", columns)
	var alterQuery string

	for _, col := range columns {
		safeColOldName := sanitizeColumnName(col.OldName)
		safeColNewName := sanitizeColumnName(col.NewName)

		log.Println("safeColOldName: ", safeColOldName)
		log.Println("safeColNewName: ", safeColNewName)

		alterQuery = fmt.Sprintf(
			"ALTER TABLE %s RENAME COLUMN %s TO %s",
			tableName,
			safeColOldName,
			safeColNewName,
		)

		_, err := cfg.RawDB.Exec(alterQuery)
		if err != nil {
			log.Fatalf("Error for add change name '%s': %w", safeColOldName, err)
		}
		log.Println("alterQuery: ", alterQuery)
	}
	return alterQuery
}
func (cfg *ApiConfig) removeColumn(tableName string, userColumns json.RawMessage) string {
	var columns []ColumnDef
	log.Println("userColumns: ", userColumns)
	if len(userColumns) > 0 && string(userColumns) != "null" {
		err := json.Unmarshal(userColumns, &columns)
		if err != nil {
			log.Fatalf("Error parsing the columns: %w", err)
		}
	}
	log.Println("columns after ummarshal: ", columns)
	var alterQuery string

	for _, col := range columns {
		safeColName := sanitizeColumnName(col.Name)

		log.Println("safeColOldName: ", safeColName)

		alterQuery = fmt.Sprintf(
			"ALTER TABLE %s DROP COLUMN %s",
			tableName,
			safeColName,
		)

		_, err := cfg.RawDB.Exec(alterQuery)
		if err != nil {
			log.Fatalf("Error for add change name '%s': %w", safeColName, err)
		}
		log.Println("alterQuery: ", alterQuery)
	}
	return alterQuery
}

func createTable(tableName string, userColumns json.RawMessage, tableId uuid.UUID) string {
	var columns []ColumnDef
	if len(userColumns) > 0 && string(userColumns) != "null" {
		err := json.Unmarshal(userColumns, &columns)
		if err != nil {
			log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
		}
	}
	log.Println("columns after ummarshal: ", columns)

	columnDefs := []string{
		fmt.Sprintf("id UUID PRIMARY KEY DEFAULT '%s'", tableId),
	}
	for _, col := range columns {
		safeColName := sanitizeColumnName(col.Name)
		sqlType := mapToSQLType(col.Type)
		columnDefs = append(columnDefs, fmt.Sprintf("%s %s", safeColName, sqlType))
	}
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "user_id", "UUID"))
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "geo_data_id", "UUID"))
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "data_status", "TEXT NOT NULL"))
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "created_at", "TIMESTAMP NOT NULL"))
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "updated_at", "TIMESTAMP NOT NULL"))
	columnDefs = append(columnDefs, fmt.Sprintf("%s %s", "deleted_at", "TIMESTAMP"))
	query := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (\n\t%s\n)",
		tableName,
		strings.Join(columnDefs, ",\n\t"),
	)

	fmt.Printf("Executing: %s\n", query)
	return query
}

// HandlerGetUserTables godoc
// @Summary      Retrieve all user_tables
// @Description  Returns all user_tables
// @Tags         usertables
// @Success      200  {array}   UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertables [get]
func (cfg *ApiConfig) HandlerGetUserTables(w http.ResponseWriter, r *http.Request) {
	user_tables_data, err := cfg.DB.GetAllUserTables(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(user_tables_data))
}

// HandlerCreateUserTable godoc
// @Summary      Create usertable
// @Description  Creates a new usertable.
// @Tags         usertables
// @Accept       json
// @Produce      json
// @Param        usertables  body  CreateUserTableParametersSwagger true  "usertables Daten"  SchemaExample({"user_id": "uuid", "project_id": "uuid", "table_name": "name of table", "created_at": "2026-07-19 12:21:10.561", "updated_at": "2026-07-19 12:21:10.659", "data_status": "pending"})
// @Success      200   {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable [post]
func (cfg *ApiConfig) HandlerCreateUserTable(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := CreateUserTableParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	// nsProjectId := sql.NullString{String: params.ProjectId, Valid: true}

	user_table, err := cfg.DB.CreateUserTable(r.Context(), database.CreateUserTableParams{
		ID:         uuid.New(),
		UserID:     params.UserID,
		TableName:  params.TableName,
		ProjectID:  params.ProjectId,
		CreatedAt:  params.CreatedAt,
		UpdatedAt:  params.UpdatedAt,
		DataStatus: params.DataStatus,
	})
	log.Println(params)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}

// HandlerGetUserTablesWithUserId godoc
// @Summary      Get user_tables with user id
// @Description  Returns all user_tables with the user id
// @Tags         usertables
// @Success      200  {array}   UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertables/user/{user_id} [get]
func (cfg *ApiConfig) HandlerGetUserTablesWithUserId(w http.ResponseWriter, r *http.Request) {
	user_id := chi.URLParam(r, "user_id")

	if user_id == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	userIdUUID, err := uuid.Parse(user_id)
	user_tables_data, err := cfg.DB.GetUserTablesWithUserId(r.Context(), userIdUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(user_tables_data))
}

// HandlerPostUserColumns godoc
// @Summary      Create columns for usertable
// @Description  Create columns for usertable.
// @Tags         usertables
// @Accept       json
// @Produce      json
// @Param        usertables  body  UserColumnParametersSwagger true  "usertables Daten"  SchemaExample({"columns_in_table": [], "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200   {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable/addColumn/{tableId} [post]
func (cfg *ApiConfig) HandlerPostUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	decoder := json.NewDecoder(r.Body)
	params := UserColumnParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nullRawMsg := pqtype.NullRawMessage{
		RawMessage: params.ColumnsInTable,
		Valid:      params.ColumnsInTable != nil,
	}
	user_table, err := cfg.DB.PutColumnsInfoWithTableId(r.Context(), database.PutColumnsInfoWithTableIdParams{
		ColumnsInTable: nullRawMsg,
		UpdatedAt:      params.UpdatedAt,
		DataStatus:     params.DataStatus,
		ID:             tableID,
	})

	uuidClean := strings.ReplaceAll(tableID.String(), "-", "")
	tableName := "user_table_" + uuidClean
	exists, err := cfg.existsDatabase(tableName)
	if !exists {
		createTable := createTable(tableName, params.ColumnsInTable, tableID)
		transaktion, tErr := cfg.RawDB.Begin()
		if tErr != nil {
			log.Fatal(tErr)
		}
		_, errCreate := transaktion.Exec(createTable)

		errCommit := transaktion.Commit()
		log.Println("Create Table: ", createTable)
		log.Println("errCreate: ", errCreate)
		log.Println("errCommit: ", errCommit)
	}
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}

// HandlerPutNewUserColumns godoc
// @Summary      Add new columns in user_table_id
// @Description  Returns the user_table_id information.
// @Tags         usertable_id
// @Produce      json
// @Param usertable_id body UserTableIdColumnParametersSwagger true "updata statue" SchemaExample({"columns_in_table": [], "updated_at": "2026-07-19 12:21:10.561"})
// @Success      200
// @Failure      500
// @Router       /usertable/addColumn/{tableId} [put]
func (cfg *ApiConfig) HandlerPutNewUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)
	decoder := json.NewDecoder(r.Body)
	params := UserTableIdColumnParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(tableID.String(), "-", "")
	tableName := "user_table_" + uuidClean
	exists, err := cfg.existsDatabase(tableName)
	log.Println("exists: ", exists)

	if exists {
		updateTabel := cfg.addNewColumn(tableName, params.ColumnsInTable)
		log.Println("Update Table ", updateTabel)
	}
	respondWithJson(w, http.StatusOK, tableName)
}

// HandlerUpdateUserColumns godoc
// @Summary      Update columns in user_table_id
// @Description  Returns the user_table_id information.
// @Tags         usertable_id
// @Produce      json
// @Param usertable_id body UserTableIdColumnParametersSwagger true "updata statue" SchemaExample({"columns_in_table": [], "updated_at": "2026-07-19 12:21:10.561"})
// @Success      200
// @Failure      500
// @Router       /usertable/updateColumn/{tableId} [put]
func (cfg *ApiConfig) HandlerUpdateUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	decoder := json.NewDecoder(r.Body)
	params := UserTableIdColumnParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	uuidClean := strings.ReplaceAll(tableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	exists, err := cfg.existsDatabase(tableName)
	log.Println("exists: ", exists)

	if exists {
		patchTabel := cfg.updateColumn(tableName, params.ColumnsInTable)
		log.Println("Patch Table ", patchTabel)
	}
	respondWithJson(w, http.StatusOK, tableName)
}

// HandlerRemoveUserColumns godoc
// @Summary      Remove a column in user_table_id
// @Description  Remove a column in user_table_id
// @Tags         usertable_id
// @Accept json
// @Param usertable_id body UserTableIdColumnParametersSwagger true "remove statue" SchemaExample({"columns_in_table": [], "updated_at": "2026-07-19 12:21:10.561"})
// @Success      200
// @Failure      500
// @Router      /usertable/removeColumn/{tableId} [delete]

func (cfg *ApiConfig) HandlerRemoveUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	decoder := json.NewDecoder(r.Body)
	params := UserTableIdColumnParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	uuidClean := strings.ReplaceAll(tableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	exists, err := cfg.existsDatabase(tableName)
	log.Println("exists: ", exists)

	if exists {
		removedColumn := cfg.removeColumn(tableName, params.ColumnsInTable)
		log.Println("Remove column ", removedColumn)
	}
	respondWithJson(w, http.StatusOK, tableName)
}

// HandlerGetUserTablesWithId godoc
// @Summary      Get user_tables with id
// @Description  Returns user_tables with id
// @Tags         usertables
// @Success      200  {object}   UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable/{table_id}/columns [get]
func (cfg *ApiConfig) HandlerGetUserTablesWithId(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")

	tableUUID, err := uuid.Parse(table_id)

	if table_id == "" {
		http.Error(w, "invalid table_id: not a valid UUID", http.StatusBadRequest)
		respondWithError(w, http.StatusBadRequest, "invalid table_id: not a valid UUID")
		return
	}

	table_columns_data, err := cfg.DB.GetUserTablesWithId(r.Context(), tableUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(table_columns_data))
}

// HandlerDeleteTableWithId godoc
// @Summary      Delete user_tables with id
// @Description  Delete user_tables with id
// @Tags         usertables
// @Accept       json
// @Produce      json
// @Param        usertables  body  DeleteParameters true  "usertables Daten"  SchemaExample({"deleted_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200   {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable/{table_id} [delete]
func (cfg *ApiConfig) HandlerDeleteTableWithId(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")
	tableUUID, errUUID := uuid.Parse(table_id)
	if errUUID != nil {
		log.Println(errUUID)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := DeleteParameters{}
	err := decoder.Decode(&params)
	ns := sql.NullTime{Time: params.DeletedAt, Valid: true}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	user_table, err := cfg.DB.DeleteATableWithId(r.Context(), database.DeleteATableWithIdParams{
		DeletedAt:  ns,
		DataStatus: params.DataStatus,
		ID:         tableUUID,
	})
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}

// HandlerUpdateUserTableStatus godoc
// @Summary     Update user_tables object status
// @Description  Returns the user_tables information.
// @Tags         usertables
// @Produce      json
// @Param usertables body UpdateStatusParameters true "usertables statue" SchemaExample({"id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable/table/setDataStatus [put]
func (cfg *ApiConfig) HandlerUpdateUserTableStatus(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateStatusParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	// ns := sql.NullString{String: params.DataStatus, Valid: true}

	user_table, err := cfg.DB.UpdateUserTableStatus(r.Context(), database.UpdateUserTableStatusParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user_table: ", user_table)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}

// HandlerGetUserTablesWithProjectId godoc
// @Summary      Retrieve all user_tables with project id
// @Description  Returns all user_tables with same project id
// @Tags         usertables
// @Success      200  {array}   UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertables/project/{project_id} [get]
func (cfg *ApiConfig) HandlerGetUserTablesWithProjectId(w http.ResponseWriter, r *http.Request) {
	project_id := chi.URLParam(r, "project_id")

	if project_id == "" {
		respondWithError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	// nsProjectId := sql.NullString{String: project_id, Valid: true}
	parsed, err := uuid.Parse(project_id)
	if err != nil {
	}

	nsProjectId := uuid.NullUUID{UUID: parsed, Valid: true}

	user_tables_data, err := cfg.DB.GetAllUserTablesWithProjectId(r.Context(), nsProjectId)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(user_tables_data))
}

// HandlerProjectIdInUserTable godoc
// @Summary     Update project id in usertables
// @Description  Returns the user_tables information.
// @Tags         usertables
// @Produce      json
// @Param usertables body ProjectIdInUserTableParametersSwagger true "usertables statue" SchemaExample({"id": "uuid", "project_id": "uuid", "updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200  {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router      /usertable/table/project [put]
func (cfg *ApiConfig) HandlerProjectIdInUserTable(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := ProjectIdInUserTableParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user_table, err := cfg.DB.UpdateProjectIdInUserTable(r.Context(), database.UpdateProjectIdInUserTableParams{
		ProjectID:  params.ProjectID,
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user_table: ", user_table)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}

// HandlerRemoveProjectInUserTable godoc
// @Summary      Remove project id in user_tables
// @Description  Returns the user_tables information.
// @Tags         usertables
// @Accept       json
// @Produce      json
// @Param        usertables  body  RemoveProjectInUserTableParameters true  "usertables Daten"  SchemaExample({"id": "uuid", "deleted_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200   {object}  UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertable/table/project/setnull [delete]
func (cfg *ApiConfig) HandlerRemoveProjectInUserTable(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := RemoveProjectInUserTableParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user_table, err := cfg.DB.RemoveProjectFromUserTable(r.Context(), database.RemoveProjectFromUserTableParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user_table: ", user_table)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}
func (cfg *ApiConfig) fetchUserTables(user_id string, w http.ResponseWriter, r *http.Request) []string {
	userIdUUID, err := uuid.Parse(user_id)
	var ids []string
	seen := make(map[string]struct{})
	user_tables_data_owned, err := cfg.DB.GetUserTablesWithUserId(r.Context(), userIdUUID)
	for _, ut := range user_tables_data_owned {
		seen[ut.ID.String()] = struct{}{}
		ids = append(ids, ut.ID.String())
	}
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
	}
	shared_projects, err := cfg.DB.GetProjectIdsFromProjectsWithShared(r.Context(), user_id)
	for _, project := range shared_projects {
		nullUUID := uuid.NullUUID{
			UUID:  project,
			Valid: true,
		}
		user_tables_shared_as_members, err := cfg.DB.GetAllSharedUserTablesWithProjectId(r.Context(), database.GetAllSharedUserTablesWithProjectIdParams{
			ProjectID: nullUUID,
			UserID:    userIdUUID})
		if err != nil {
		}
		for _, ut := range user_tables_shared_as_members {
			if _, exists := seen[ut.ID.String()]; exists {
				continue
			}
			seen[ut.ID.String()] = struct{}{}
			ids = append(ids, ut.ID.String())
		}
	}
	user_as_creator_projects, err := cfg.DB.GetProjectsWithUserId(r.Context(), userIdUUID)
	for _, project := range user_as_creator_projects {
		nullUUID := uuid.NullUUID{
			UUID:  project.ID,
			Valid: true,
		}
		user_tables_shared_from_members, err := cfg.DB.GetAllUserTablesWithProjectId(r.Context(), nullUUID)
		if err != nil {
		}
		for _, ut := range user_tables_shared_from_members {
			if _, exists := seen[ut.ID.String()]; exists {
				continue
			}
			seen[ut.ID.String()] = struct{}{}
			ids = append(ids, ut.ID.String())
		}
	}
	return ids
}

// HandlerGetOwnedAndSharedUserTablesWithUserId godoc
// @Summary      Retrieve all user_tables with user id
// @Description  Returns all user_tables with user id, include created user_tables from this user and shared user_tables for this user
// @Tags         usertables
// @Success      200  {array}   UserTablesdbUserTablesSwagger
// @Failure      500
// @Router       /usertables/user/all/{user_id} [get]
func (cfg *ApiConfig) HandlerGetOwnedAndSharedUserTablesWithUserId(w http.ResponseWriter, r *http.Request) {
	var user_tables_all []database.UserTable
	user_id := chi.URLParam(r, "user_id")
	if user_id == "" {
		http.Error(w, "invalid user_id: not a valid UUID", http.StatusBadRequest)
		respondWithError(w, http.StatusBadRequest, "invalid user_id: not a valid UUID")
		return
	}
	ids := cfg.fetchUserTables(user_id, w, r)
	for _, id := range ids {
		idUuid, err := uuid.Parse(id)
		if err != nil {
			return
		}
		user_tables, err := cfg.DB.GetUserTablesWithId(r.Context(), idUuid)
		user_tables_all = append(user_tables_all, user_tables)
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(user_tables_all))
}
