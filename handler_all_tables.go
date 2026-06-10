package main

import (
	"fmt"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"log"
	"net/http"
	"strings"
)

type UserColumn struct {
	Name   string                   `json:"name"`
	Result []map[string]interface{} `json:"result"`
}

type GeoDataWithTableId struct {
	TableId string          `json:"table_id"`
	DataGeo []GeoDataParams `json:"data_geo"`
}
type Data struct {
	User        []UserParams         `json:"user"`
	UserTables  []UserTableParams    `json:"user_tables"`
	Columns     []string             `json:"columns"`
	UserColumns []UserColumn         `json:"user_columns"`
	GeoData     []GeoDataWithTableId `json:"geo_data"`
}

func (cfg *apiConfig) handlerGetInfosWithUserId(w http.ResponseWriter, r *http.Request) {
	var user []UserParams
	var userTables []UserTableParams
	var userColumnNames []string
	var userCols []UserColumn
	var geoData []GeoDataWithTableId
	var query string

	user_id := chi.URLParam(r, "user_id")
	if user_id == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	userIdUUID, err := uuid.Parse(user_id)

	// User Info
	user_data, err := cfg.DB.GetUserWithId(r.Context(), userIdUUID)
	user = append(user, UserParams{
		ID:    user_data.ID,
		Name:  user_data.Name,
		Email: user_data.Email,
	})

	// Get All Tables from a UserId
	user_tables_data, err := cfg.DB.GetUserTablesWithUserId(r.Context(), userIdUUID)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user_tables_data")
		return
	}

	for _, t := range user_tables_data {
		userTables = append(userTables, UserTableParams{
			ID:             t.ID,
			UserID:         t.UserID,
			TableName:      t.TableName,
			ColumnsInTable: t.ColumnsInTable,
			CreatedAt:      t.CreatedAt,
			UpdatedAt:      t.UpdatedAt,
			DeletedAt:      t.DeletedAt,
			DataStatus:     t.DataStatus,
		})
		// Get all user_columns name from all tables
		uuidClean := strings.ReplaceAll(t.ID.String(), "-", "")
		tableName := "user_table_" + uuidClean
		userColumnNames = append(userColumnNames, tableName)
		// Get all geo_data from the Table with id
		nullUUID := uuid.NullUUID{
			UUID:  t.ID,
			Valid: true,
		}
		geo_data, err := cfg.DB.GetAllGeoDataWithTableId(r.Context(), nullUUID)
		log.Println("err: ", err)
		log.Println("geo_data: ", geo_data)
		var result []GeoDataParams

		for _, g := range geo_data {
			result = append(result, GeoDataParams{
				ID:           g.ID,
				TableID:      g.TableID,
				ColumnID:     g.ColumnID,
				Properties:   g.Properties,
				GeometryData: g.GeometryData,
				CreatedAt:    g.CreatedAt,
				UpdatedAt:    g.UpdatedAt,
				DeletedAt:    g.DeletedAt,
				DataStatus:   g.DataStatus,
			})

		}
		geoData = append(geoData, GeoDataWithTableId{
			TableId: t.ID.String(),
			DataGeo: result,
		})
	}

	// Get all user_columns with name (user_column_{table_id})
	for _, ucName := range userColumnNames {
		query = fmt.Sprintf(
			"SELECT * FROM %s",
			ucName,
		)
		colRows, err := cfg.RawDB.Query(query)

		log.Println("alterQuery: ", query)
		log.Println("err: ", err)

		if err != nil {
			log.Printf("query error for %s: %v", ucName, err)
			continue
		}

		defer colRows.Close()
		columns, err := colRows.Columns()
		if err != nil {
			respondWithJson(w, http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
			return
		}
		var result []map[string]interface{}
		for colRows.Next() {
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}

			if err := colRows.Scan(valuePtrs...); err != nil {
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

			log.Println("result: ", result)
		}
		userCols = append(userCols, UserColumn{
			Name:   ucName,
			Result: result,
		})

	}

	data := Data{
		User:        user,
		UserTables:  userTables,
		Columns:     userColumnNames,
		UserColumns: userCols,
		GeoData:     geoData,
	}
	respondWithJson(w, http.StatusOK, data)
}
