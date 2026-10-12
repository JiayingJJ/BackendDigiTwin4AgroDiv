package handlers

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi"
	"github.com/lib/pq"
	"log"
	"net/http"
	"strings"
)
// HandlerGetDataReport godoc
// @Summary Download data
// @Description Download data in csv
// @Tags report
// @Accept json
// @Produce      json
// @Param report body object true "Report Daten" SchemaExmaple({"add_geo_info": "geo_data", "not_selected_columns": ["columnName1", "columnName2"]})
// @Success      200
// @Failure      500
// @Router       /report/{user_table_id} [post]
func (cfg *ApiConfig) HandlerGetDataReport(w http.ResponseWriter, r *http.Request) {
	exceptInGeoData := []string{"user_id", "id", "created_at", "updated_at", "deleted_at", "data_status"}
	type parameters struct {
		NotSelectedColumns json.RawMessage `json:"not_selected_columns"`
		AddGeoInfo         string          `json:"add_geo_info"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	var exceptFromUser []string

	errExceptFromUser := json.Unmarshal([]byte(params.NotSelectedColumns), &exceptFromUser)
	if errExceptFromUser != nil {
		log.Println(errExceptFromUser)
	}

	fmt.Println("exceptFromUser: ", exceptFromUser)

	user_table_id := chi.URLParam(r, "user_table_id")
	uuidClean := strings.ReplaceAll(user_table_id, "-", "")
	tableName := "user_table_" + uuidClean

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	header := make([]string, 0)

	queryGetColumnNameForHeader := `
        SELECT column_name 
        FROM information_schema.columns 
        WHERE table_schema = 'public'
  		AND table_name = $1
  		AND column_name <> ALL($2::text[])
		ORDER BY ordinal_position;
    `

	rowsUserTableId, errRowsUserTableId := cfg.RawDB.Query(queryGetColumnNameForHeader, tableName, pq.Array(exceptFromUser))
	if errRowsUserTableId != nil {
		log.Fatalf("Error for get all the columns 1: %s", errRowsUserTableId)
	}
	defer rowsUserTableId.Close()
	for rowsUserTableId.Next() {
		var colName string
		if err := rowsUserTableId.Scan(&colName); err != nil {
			log.Fatalf("Error for get all the columns 2: %s", err)
		}
		header = append(header, colName)
	}
	if err := rowsUserTableId.Err(); err != nil {
		log.Fatalf("Error while iterating rows: %s", err)
	}

	if params.AddGeoInfo == "geo_data" {
		rowsGeoData, errRowsGeoData := cfg.RawDB.Query(
			queryGetColumnNameForHeader,
			"geo_data",
			pq.Array(exceptInGeoData),
		)
		if errRowsGeoData != nil {
			log.Fatalf("Error for get all the columns 3: %s", errRowsGeoData)
		}
		defer rowsGeoData.Close()
		for rowsGeoData.Next() {
			var colName string
			if err := rowsGeoData.Scan(&colName); err != nil {
				log.Fatalf("Error for get all the columns 4: %s", err)

			}
			header = append(header, colName)
		}
	}
	log.Println("header:", header)
	writer.Write(header)

	queryGetNotShowColumn := `
    SELECT string_agg(
        format('%I.%I', $1::text, column_name),
        ', ' ORDER BY ordinal_position
    )
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = $2
      AND column_name <> ALL($3::text[])
`

	var columnsGetNotShowColumnGeoData sql.NullString
	var queryGet string

	if params.AddGeoInfo == "geo_data" {
		errGetNotShowColumn := cfg.RawDB.QueryRow(
			queryGetNotShowColumn,
			"geo",
			"geo_data",
			pq.Array(exceptInGeoData),
		).Scan(&columnsGetNotShowColumnGeoData)

		if err != nil {
			log.Println("Error for get all the columns 5:", err)
			return
		}
		log.Println("errGetNotShowColumn:", errGetNotShowColumn)

		queryGet = fmt.Sprintf(
			"SELECT u.*, %s FROM %s AS u LEFT JOIN geo_data AS geo ON u.geo_data_id = geo.id",
			columnsGetNotShowColumnGeoData.String,
			tableName)
	} else {
		queryGet = fmt.Sprintf(
			"SELECT * FROM %s",
			tableName)
	}
	rowsColumn, err := cfg.RawDB.Query(queryGet)

	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}
	defer rowsColumn.Close()

	columns, err := rowsColumn.Columns()
	if err != nil {
		respondWithJson(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	var results []map[string]interface{}
	for rowsColumn.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rowsColumn.Scan(valuePtrs...); err != nil {
			respondWithJson(w, http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
			return
		}

		rowColumn := make(map[string]interface{})

		for i, col := range columns {
			rowColumn[col] = convertValue(values[i])
		}
		results = append(results, rowColumn)
	}
	if len(results) == 0 {
		respondWithJson(w, http.StatusNotFound, map[string]string{
			"error": "Kein Eintrag gefunden",
		})
		return
	}
	log.Println("results:", results)

	for _, r := range results {
		recordForCSV := make([]string, 0, len(header))

		for _, columnName := range header {
			value := r[columnName]

			if value == nil {
				recordForCSV = append(recordForCSV, "")
			} else {
				recordForCSV = append(recordForCSV, fmt.Sprint(value))
			}
		}
		log.Println("recordForCSV:", recordForCSV)
		if err := writer.Write(recordForCSV); err != nil {
			panic(err)
		}
	}

	if err := writer.Error(); err != nil {
		panic(err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		fmt.Println("Error flushing CSV writer:", err)
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, tableName),
	)
	w.Write(buf.Bytes())
}
