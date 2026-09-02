package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"github.com/go-chi/chi"
	"log"
	"net/http"
	"strings"
)

func (cfg *ApiConfig) HandlerGetDataReport(w http.ResponseWriter, r *http.Request) {
	user_table_id := chi.URLParam(r, "user_table_id")

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	header := make([]string, 0)

	uuidClean := strings.ReplaceAll(user_table_id, "-", "")
	tableName := "user_table_" + uuidClean

	query := `
        SELECT column_name 
        FROM information_schema.columns 
        WHERE table_name = $1
    `
	rows, err := cfg.RawDB.Query(query, tableName)
	if err != nil {
		fmt.Errorf("Error for get all the columns: %s", err)
	}
	defer rows.Close()
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			fmt.Errorf("Error for get all the columns: %s", err)

		}
		log.Printf("colName: %s", colName)
		header = append(header, colName)
	}
	writer.Write(header)

	queryGet := fmt.Sprintf(
		"SELECT * FROM %s",
		tableName)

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
