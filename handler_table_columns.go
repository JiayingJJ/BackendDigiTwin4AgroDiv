package main

import (
	"encoding/json"
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"log"
	"net/http"
	"fmt"
	"regexp"
	"strings"

	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
)

func mapToSQLType(jsonType string) string {
	switch jsonType {
	case "text":
		return "TEXT"
	case "select":
		return "TEXT"
	case "radio":
		return "TEXT"
	case "number":
		return "INTEGER"
	case "date":
		return "DATE"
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
		sqlType := "TEXT"
		columnDefs = append(columnDefs, fmt.Sprintf("%s %s", safeColName, sqlType))
	}
	query := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (\n\t%s\n)",
		tableName,
		strings.Join(columnDefs, ",\n\t"),
	)

	fmt.Printf("Executing: %s\n", query)
	return query
}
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

	tableUUID, err := uuid.Parse(table_id)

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
		TableID uuid.UUID       `json:"table_id"`
		Columns json.RawMessage `json:"columns"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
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
		CreatedAt: params.CreatedAt,
		UpdatedAt: params.UpdatedAt,
	})

	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean
	createTable := createTable(tableName, params.Columns, params.TableID)
	transaktion, tErr := cfg.RawDB.Begin()
	 if tErr != nil {
        log.Fatal(tErr)
    }
	_, errCreate := transaktion.Exec(createTable)
	
	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	log.Println("table_columns: ", table_columns)
	respondWithJson(w, http.StatusOK, table_columns)
}