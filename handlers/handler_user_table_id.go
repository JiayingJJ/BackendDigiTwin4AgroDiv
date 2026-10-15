package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"log"
	"net/http"
	"strings"
	"time"
)

type UserColumns struct {
	Name  string  `json:"name"`
	Value *string `json:"value"`
}

func convertValue(val interface{}) interface{} {
	switch v := val.(type) {
	case []byte:
		str := string(v)
		if id, err := uuid.Parse(str); err == nil {
			return id
		}
		return str
	case int64:
		return v
	case float64:
		return v
	case bool:
		return v
	case time.Time:
		return v
	case nil:
		return nil
	default:
		return v
	}
}

func setNULLIfNull(raw json.RawMessage) (json.RawMessage, error) {
	var items []UserColumns
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}

	for i := range items {
		if items[i].Value != nil && *items[i].Value == "number_as_null" {
			v := "NULL"
			items[i].Value = &v
		}
	}

	out, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(out), nil
}
func insertValueInUserTable(tableName string, userColumns json.RawMessage) (string, []interface{}) {
	var columns []ColumnValue
	log.Println("userColumns in insertValueInUserTable: ", string(userColumns))
	out, errNull := setNULLIfNull(userColumns)
	if errNull != nil {
		log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", errNull)
	}
	if len(out) > 0 && string(out) != "null" {
		err := json.Unmarshal(out, &columns)
		if err != nil {
			log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
		}
	}

	var names []string
	var values []interface{}
	names = append(names, "id")
	values = append(values, uuid.New())
	for _, col := range columns {
		names = append(names, col.Name)
		values = append(values, col.Value)
	}
	for i := range values {
		if values[i] == "NULL" {
			values[i] = sql.NullInt64{Valid: false}
		}
	}

	out, err := json.Marshal(values)
	if err != nil {
		log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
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

	return query, values
}
func updateValueInUserTable(tableName string, userColumns json.RawMessage, columnId string) (string, []interface{}) {
	var columns []ColumnValue
	log.Println("userColumns in updateValueInUserTable: ", string(userColumns))
	out, errNull := setNULLIfNull(userColumns)
	if errNull != nil {
		log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", errNull)
	}
	if len(out) > 0 && string(out) != "null" {
		err := json.Unmarshal(out, &columns)
		if err != nil {
			log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
		}
	}
	var names []string
	var values []interface{}
	for _, col := range columns {
		names = append(names, col.Name)
		if col.Value == "" {
			values = append(values, "NULL")

		} else {
			values = append(values, convertValue(col.Value))
		}
	}
	for i := range values {
		if values[i] == "NULL" {
			values[i] = sql.NullInt64{Valid: false}
		}
	}

	out, err := json.Marshal(values)
	if err != nil {
		log.Fatalf("Fehler beim Parsen des verschachtelten 'columns'-Arrays: %v", err)
	}
	placeholders := make([]string, len(values))
	for i := range placeholders {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	values = append(values, columnId)
	query := fmt.Sprintf(
		"UPDATE %s SET (%s) = (%s) WHERE id = $%d",
		tableName,
		strings.Join(names, ", "),
		strings.Join(placeholders, ", "),
		len(values),
	)
	log.Println("query updateValueInUserTable: ", query)
	log.Println("values updateValueInUserTable: ", values)

	return query, values
}

// HandlerInsertValueInUserTableWithId godoc
// @Summary Insert value in user_table_id
// @Description Insert value in user_table_id
// @Tags usertable_id
// @Accept json
// @Produce      json
// @Param usertable_id body InsertValueInUserTableIdParametersSwagger true "Project Daten" SchemaExmaple({"table_id": "uuid", "columns": [{}]})
// @Success      200
// @Failure      500
// @Router       /usertable/columns/addValue [post]
func (cfg *ApiConfig) HandlerInsertValueInUserTableWithId(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := InsertValueInUserTableIdParameters{}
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
		ID:          insertValue[0].(uuid.UUID),
		UserTableID: params.TableID.String(),
	}
	respondWithJson(w, http.StatusOK, response)
}

// HandlerUpdateValueInUserTableWithId godoc
// @Summary Update value in user_table_id
// @Description Update value in user_table_id
// @Tags usertable_id
// @Accept json
// @Produce      json
// @Param usertable_id body UpdateValueInUserTableIdParametersSwagger true "Project Daten" SchemaExmaple({"table_id": "uuid", "column_id": "uuid", "columns": [{}]})
// @Success      200
// @Failure      500
// @Router       /usertable/columns/updateValue [post]
func (cfg *ApiConfig) HandlerUpdateValueInUserTableWithId(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := UpdateValueInUserTableIdParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	updateQuery, updateValue := updateValueInUserTable(tableName, params.Columns, params.ColumnId)
	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}
	log.Println("updateQuery: ", updateQuery)
	log.Println("updateValue: ", updateValue)

	_, errCreate := transaktion.Exec(updateQuery, updateValue...)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)

	respondWithJson(w, http.StatusOK, "update column")
}

// HandlerUserTableColumnSetDataStatus godoc
// @Summary      Update user_table_id object status
// @Description  Update user_table_id object status with id and user_tables id
// @Tags         usertable_id
// @Produce      json
// @Param        usertable_id  body UserTableIdUpdateStatusParameters  true  "Project data"  SchemaExample({"id": "uuid", "table_id": "uuid","updated_at": "2026-07-19 12:21:10.561", "data_status": "pending"})
// @Success      200
// @Failure      500
// @Router      /usertable/column/setDataStatus [put]
func (cfg *ApiConfig) HandlerUserTableColumnSetDataStatus(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	params := UserTableIdUpdateStatusParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	query := fmt.Sprintf(
		"UPDATE %s SET data_status = $1, updated_at = $2 WHERE id = $3",
		tableName,
	)
	log.Println("query for update status: ", query)

	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}
	_, errCreate := transaktion.Exec(query, params.DataStatus, params.UpdatedAt, params.ID)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	respondWithJson(w, http.StatusOK, query)
}

// HandlerGetTableDataWithId godoc
// @Summary      Get usertable_id with id
// @Description  Get usertable_id with id
// @Tags         usertable_id
// @Success      200
// @Failure      500
// @Router      /usertable/{table_id}/column/{id} [get]
func (cfg *ApiConfig) HandlerGetTableDataWithId(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	table_id := chi.URLParam(r, "table_id")
	uuidClean := strings.ReplaceAll(table_id, "-", "")
	tableName := "user_table_" + uuidClean
	query := fmt.Sprintf(
		"SELECT * FROM %s WHERE id = $1",
		tableName,
	)

	rows, err := cfg.RawDB.Query(query, id)
	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	var result []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			respondWithJson(w, http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
			return
		}

		row := make(map[string]interface{})

		for i, col := range columns {
			row[col] = convertValue(values[i])
		}

		result = append(result, row)
	}

	if len(result) == 0 {
		respondWithJson(w, http.StatusNotFound, map[string]string{
			"error": "Kein Eintrag gefunden",
		})
		return
	}

	respondWithJson(w, http.StatusOK, result[0])
}

// HandlerGetAllTableData godoc
// @Summary      Get all data in usertable_id with id
// @Description  Get all data in usertable_id with id
// @Tags         usertable_id
// @Success      200
// @Failure      500
// @Router      /usertable/{table_id}/column [get]
func (cfg *ApiConfig) HandlerGetAllTableData(w http.ResponseWriter, r *http.Request) {
	table_id := chi.URLParam(r, "table_id")
	uuidClean := strings.ReplaceAll(table_id, "-", "")
	tableName := "user_table_" + uuidClean
	query := fmt.Sprintf(
		"SELECT * FROM %s",
		tableName,
	)

	rows, err := cfg.RawDB.Query(query)
	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	var result []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			respondWithJson(w, http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
			return
		}

		row := make(map[string]interface{})

		for i, col := range columns {
			row[col] = convertValue(values[i])
		}
		fmt.Printf("result fmt: %s\n", row)

		result = append(result, row)
	}

	if len(result) == 0 {
		respondWithJson(w, http.StatusNotFound, map[string]string{
			"error": "Kein Eintrag gefunden",
		})
		return
	}
	respondWithJson(w, http.StatusOK, result)
}

// HandlerDeleteUserTableIdWithId godoc
// @Summary      Delete a usertable_id with id
// @Description  Delete a usertable_id with id
// @Tags         usertable_id
// @Accept json
// @Param usertable_id body DeleteUserTableIdParameters true "updata statue" SchemaExmaple({"id": "uuid", "table_id": "uuid", "data_status": "pending", "deleted_at":"2026-07-19 12:21:10.561"})
// @Success      200
// @Failure      500
// @Router      /usertablesid/remove [delete]
func (cfg *ApiConfig) HandlerDeleteUserTableIdWithId(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := DeleteUserTableIdParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean
	query := fmt.Sprintf(
		"UPDATE %s SET deleted_at = $1, data_status = $2 WHERE id = $3",
		tableName,
	)

	log.Println("query for update status: ", query)
	ns := sql.NullTime{Time: params.DeletedAt, Valid: true}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}

	_, errCreate := transaktion.Exec(query, ns, "pending", params.ID)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	respondWithJson(w, http.StatusOK, query)
}

// HandlerUpdateGeoDataIdInUserTableWithId godoc
// @Summary Update geo_data_id in user_table_id
// @Description Update geo_data_id in user_table_id
// @Tags usertable_id
// @Accept json
// @Produce      json
// @Param usertable_id body UpdateGeoDataIdInUserTableIdParameters true "Project Daten" SchemaExmaple({"table_id": "uuid", "column_id": "uuid", "geo_data_id": "uuid", "data_status": "pending", "updated_at":"2026-07-19 12:21:10.561"})
// @Success      200
// @Failure      500
// @Router       /usertable/{table_id}/column/geodata [post]
func (cfg *ApiConfig) HandlerUpdateGeoDataIdInUserTableWithId(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	params := UpdateGeoDataIdInUserTableIdParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	uuidClean := strings.ReplaceAll(params.TableID.String(), "-", "")
	tableName := "user_table_" + uuidClean

	query := fmt.Sprintf(
		"UPDATE %s SET geo_data_id = $1, updated_at = $2, data_status = $3 WHERE id = $4",
		tableName,
	)

	transaktion, tErr := cfg.RawDB.Begin()
	if tErr != nil {
		log.Fatal(tErr)
	}
	_, errCreate := transaktion.Exec(query, params.GeoDataId, params.UpdatedAt, params.DataStatus, params.ColumnId)

	errCommit := transaktion.Commit()
	log.Println("errCreate: ", errCreate)
	log.Println("errCommit: ", errCommit)
	respondWithJson(w, http.StatusOK, fmt.Sprintf("update geo_data_id in column %s", query))
}
