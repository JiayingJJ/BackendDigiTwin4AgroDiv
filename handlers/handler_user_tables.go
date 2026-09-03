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
	"time"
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
			log.Fatalf("Error parsing the columns: %w", err)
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
func (cfg *ApiConfig) HandlerGetUserTables(w http.ResponseWriter, r *http.Request) {

	user_tables_data, err := cfg.DB.GetAllUserTables(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(user_tables_data))
}
func (cfg *ApiConfig) HandlerCreateUserTable(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		UserID     uuid.UUID     `json:"user_id"`
		TableName  string        `json:"table_name"`
		ProjectId  uuid.NullUUID `json:"project_id"`
		CreatedAt  time.Time     `json:"created_at"`
		UpdatedAt  time.Time     `json:"updated_at"`
		DataStatus string        `json:"data_status"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
func (cfg *ApiConfig) HandlerPostUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	type parameters struct {
		ColumnsInTable json.RawMessage `json:"columns_in_table"`
		UpdatedAt      time.Time       `json:"updated_at"`
		DataStatus     string          `json:"data_status"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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

func (cfg *ApiConfig) HandlerPutNewUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	type parameters struct {
		ColumnsInTable json.RawMessage `json:"columns_in_table"`
		UpdatedAt      string          `json:"updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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

func (cfg *ApiConfig) HandlerUpdateUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	type parameters struct {
		ColumnsInTable json.RawMessage `json:"columns_in_table"`
		UpdatedAt      string          `json:"updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
func (cfg *ApiConfig) HandlerRemoveUserColumns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "tableId")
	tableID, errTableID := uuid.Parse(id)
	log.Println("errTableID: ", errTableID)

	type parameters struct {
		ColumnsInTable json.RawMessage `json:"columns_in_table"`
		UpdatedAt      string          `json:"updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
func (cfg *ApiConfig) HandlerGetColumnsWithTableId(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")

	tableUUID, err := uuid.Parse(table_id)

	if table_id == "" {
		http.Error(w, "invalid table_id: not a valid UUID", http.StatusBadRequest)
		respondWithError(w, http.StatusBadRequest, "invalid table_id: not a valid UUID")
		return
	}

	table_columns_data, err := cfg.DB.GetColumnsInfoWithTableId(r.Context(), tableUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}
	respondWithJson(w, http.StatusOK, databaseUserTablesToUserTables(table_columns_data))
}
func (cfg *ApiConfig) HandlerDeleteTableWithId(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")
	tableUUID, errUUID := uuid.Parse(table_id)
	if errUUID != nil {
		log.Println(errUUID)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get table_columns_data")
		return
	}

	type parameters struct {
		DeletedAt  time.Time `json:"deleted_at"`
		DataStatus string    `json:"data_status"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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

func (cfg *ApiConfig) HandlerUpdateUserTableStatus(w http.ResponseWriter, r *http.Request) {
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
	// ns := sql.NullString{String: params.DataStatus, Valid: true}

	user_table, err := cfg.DB.UpdateUserTableStatus(r.Context(), database.UpdateUserTableStatusParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user_table: ", user_table)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}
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
func (cfg *ApiConfig) HandlerProjectIdInUserTable(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ID         uuid.UUID     `json:"id"`
		ProjectID  uuid.NullUUID `json:"project_id"`
		DataStatus string        `json:"data_status"`
		UpdatedAt  time.Time     `json:"updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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

func (cfg *ApiConfig) HandlerRemoveProjectInUserTable(w http.ResponseWriter, r *http.Request) {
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

	user_table, err := cfg.DB.RemoveProjectFromUserTable(r.Context(), database.RemoveProjectFromUserTableParams{
		DataStatus: params.DataStatus,
		UpdatedAt:  params.UpdatedAt,
		ID:         params.ID,
	})
	log.Println("updated user_table: ", user_table)
	respondWithJson(w, http.StatusOK, databaseUserTableToUserTable(user_table))
}
