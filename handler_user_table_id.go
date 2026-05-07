package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func insertValueInUserTable(tableName string, userColumns json.RawMessage) (string, []interface{}) {
	var columns []ColumnValue
	if len(userColumns) > 0 && string(userColumns) != "null" {
		err := json.Unmarshal(userColumns, &columns)
		if err != nil {
			log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
		}
	}
	log.Println("columns after ummarshal: ", columns)

	var names []string
	var values []interface{}
	names = append(names, "id")
	values = append(values, uuid.New())
	for _, col := range columns {
		names = append(names, col.Name)
		values = append(values, col.Value)
	}
	placeholders := make([]string, len(values))
	for i := range placeholders {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		tableName,
		strings.Join(names, ", "),
		strings.Join(placeholders, ", "),
	)
	log.Println("query insertValueInUserTable: ", query)

	fmt.Printf("Executing: %s\n", query)
	return query, values
}
func (cfg *apiConfig) handlerInsertValueInUserTableWithId(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		TableID uuid.UUID       `json:"table_id"`
		Columns json.RawMessage `json:"columns"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean
	insertQuery, insertValue := insertValueInUserTable(tableName, params.Columns)
	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}
	log.Println("insertQuery: ", insertQuery)
	log.Println("insertValue: ", insertValue)

	_, errCreate := transaktion.Exec(insertQuery, insertValue...)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	response := &InsertResponse{
		ID:     insertValue[0].(uuid.UUID),
		UserID: insertValue[3].(string),
	}
	respondWithJson(w, http.StatusOK, response)
}

func (cfg *apiConfig) handlerUserTableColumnSetDataStatus(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ID         uuid.UUID `json:"id"`
		TableID    uuid.UUID `json:"table_id"`
		DataStatus string    `json:"data_status"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	query := fmt.Sprintf(
		"UPDATE %s SET data_status = $1 WHERE id = $2",
		tableName,
	)
	log.Println("query for update status: ", query)

	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}
	_, errCreate := transaktion.Exec(query, params.DataStatus, params.ID)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	respondWithJson(w, http.StatusOK, query)
}
