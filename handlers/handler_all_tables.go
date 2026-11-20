package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"log"
	"net/http"
	"strings"
	"time"
)

type UserColumn struct {
	Name   string                   `json:"name"`
	Result []map[string]interface{} `json:"result"`
}


func (cfg *ApiConfig) existsIdInDatabase(tableName string, id uuid.UUID) (bool, error) {
	query := fmt.Sprintf(
		"SELECT EXISTS(SELECT 1 FROM %s WHERE id = '%s')",
		tableName,
		id,
	)
	log.Println("query: ", query)
	var exists bool
	err := cfg.RawDB.QueryRow(query).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("Error for check exist: %w", err)
	}
	return exists, nil
}

// HandlerGetInfosWithUserId godoc
// @Summary      Get all databases with user id
// @Description  Get all info
// @Tags         api
// @Success      200  {object} SQLiteDatabasesSwagger
// @Failure      500
// @Router      /api/data/{user_id} [get]
func (cfg *ApiConfig) HandlerGetInfosWithUserId(w http.ResponseWriter, r *http.Request) {
	var user []UserParams
	var userTables []UserTableParams
	var userColumnNames []string
	var userCols []UserColumn
	var projects []ProjectsParams
	var query string
	var geoData []GeoDataParams

	user_id := chi.URLParam(r, "user_id")
	if user_id == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	userIdUUID, err := uuid.Parse(user_id)
	log.Println("err: ", err)

	// User Info
	user_data, err := cfg.DB.GetUserWithId(r.Context(), userIdUUID)
	user = append(user, UserParams{
		ID:         user_data.ID,
		Name:       user_data.Name,
		Email:      user_data.Email,
		CreatedAt:  user_data.CreatedAt,
		UpdatedAt:  user_data.UpdatedAt,
		DeletedAt:  user_data.DeletedAt,
		DataStatus: user_data.DataStatus,
	})

	// GetAllProjectsWithUserId
	projects_data, err := cfg.DB.GetProjectsWithUserId(r.Context(), userIdUUID)
	for _, p := range projects_data {
		if !p.DeletedAt.Valid {
			projects = append(projects, ProjectsParams{
				ID:          p.ID,
				Name:        p.Name,
				CreatorID:   p.CreatorID,
				Members:     p.Members,
				GeoIds:      p.GeoIds,
				Description: p.Description,
				CreatedAt:   p.CreatedAt,
				UpdatedAt:   p.UpdatedAt,
				DeletedAt:   p.DeletedAt,
				DataStatus:  p.DataStatus,
			})
		}
	}
	// GetAllProjectsWithSharedFromAUser
	projects_data_shared, err := cfg.DB.GetAllProjectsWithSharedFromAUser(r.Context(), user_id)
	for _, p := range projects_data_shared {
		if !p.DeletedAt.Valid {
			projects = append(projects, ProjectsParams{
				ID:          p.ID,
				Name:        p.Name,
				CreatorID:   p.CreatorID,
				Members:     p.Members,
				GeoIds:      p.GeoIds,
				Description: p.Description,
				CreatedAt:   p.CreatedAt,
				UpdatedAt:   p.UpdatedAt,
				DeletedAt:   p.DeletedAt,
				DataStatus:  p.DataStatus,
			})
		}
	}
	// Get All Tables from a UserId
	userTablesids := cfg.fetchUserTables(user_id, w, r)
	for _, id := range userTablesids {
		idUuid, err := uuid.Parse(id)
		if err != nil {
			return
		}
		user_tables, err := cfg.DB.GetUserTablesWithId(r.Context(), idUuid)
		if !user_tables.DeletedAt.Valid {
			userTables = append(userTables, UserTableParams{
				ID:             user_tables.ID,
				UserID:         user_tables.UserID,
				ProjectID:      user_tables.ProjectID,
				TableName:      user_tables.TableName,
				ColumnsInTable: user_tables.ColumnsInTable,
				CreatedAt:      user_tables.CreatedAt,
				UpdatedAt:      user_tables.UpdatedAt,
				DeletedAt:      user_tables.DeletedAt,
				DataStatus:     user_tables.DataStatus,
			})
		}
		// Get all user_columns name from all tables
		uuidClean := strings.ReplaceAll(user_tables.ID.String(), "-", "")
		tableName := "user_table_" + uuidClean
		userColumnNames = append(userColumnNames, tableName)
	}
	// Get all geo_data
	geoDataIds := cfg.fetchGeoData(user_id, w, r)
	for _, id := range geoDataIds {
		idUuid, err := uuid.Parse(id)
		if err != nil {
			return
		}
		geo_data_with_id, err := cfg.DB.GetGeoDataWithId(r.Context(), idUuid)
		geoData = append(geoData, GeoDataParams{
			ID:           geo_data_with_id.ID,
			UserID:       geo_data_with_id.UserID,
			Properties:   geo_data_with_id.Properties,
			Color:        geo_data_with_id.Color,
			GeometryData: geo_data_with_id.GeometryData,
			CreatedAt:    geo_data_with_id.CreatedAt,
			UpdatedAt:    geo_data_with_id.UpdatedAt,
			DeletedAt:    geo_data_with_id.DeletedAt,
			DataStatus:   geo_data_with_id.DataStatus,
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

			// log.Println("result: ", result)
		}
		userCols = append(userCols, UserColumn{
			Name:   ucName,
			Result: result,
		})

	}

	data := SQLiteDatabases{
		User:        user,
		Projects:    projects,
		UserTables:  userTables,
		Columns:     userColumnNames,
		UserColumns: userCols,
		GeoData:     geoData,
	}
	respondWithJson(w, http.StatusOK, data)
}

// HandlerUpdateData godoc
// @Summary      Update data from opfs
// @Description  Update data from opfs
// @Tags         api
// @Accept       json
// @Produce      json
// @Param        api  body  UpdateDataFromOPFSParametersSwagger  true  "Project data"  SchemaExample({"opfs_info": [{}]})
// @Success      200   {object}  ProjectsdbProjectsSwagger
// @Failure      500
// @Router      /api/update/data [post]
func (cfg *ApiConfig) HandlerUpdateData(w http.ResponseWriter, r *http.Request) {
	var userTables []UserTableParams
	decoder := json.NewDecoder(r.Body)
	params := UpdateDataFromOPFSParameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	nullRawMsgUserTables := pqtype.NullRawMessage{
		RawMessage: params.OPFSInfo,
		Valid:      params.OPFSInfo != nil,
	}
	if !nullRawMsgUserTables.Valid || nullRawMsgUserTables.RawMessage == nil {
		fmt.Println("null oder ungültig")
		return
	}

	var info map[string]interface{}

	errUnmarshal := json.Unmarshal(nullRawMsgUserTables.RawMessage, &info)
	log.Println("errUnmarshal: ", errUnmarshal)

	ut, ok := info["user_tables"]
	if !ok || ut == nil {
		log.Println("user_tables fehlt oder ist null")
		return
	}

	arr, ok := ut.([]interface{})
	log.Println("data after ummarshal: ", info)
	// log.Println("data after ummarshal: ", info["geo_data"])
	for i, item := range arr {
		log.Println("data  i: ", i)
		log.Println("data  item: ", item)

		obj, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		id, _ := obj["id"].(string)
		idUUID, err := uuid.Parse(id)
		if err != nil {
			fmt.Println("invalid uuid:", err)
			return
		}

		userId, _ := obj["user_id"].(string)
		userIdUUID, err := uuid.Parse(userId)
		if err != nil {
			fmt.Println("invalid uuid:", err)
			return
		}

		tCreated, err := time.Parse(time.RFC3339, obj["created_at"].(string))
		tUpdated, err := time.Parse(time.RFC3339, obj["updated_at"].(string))
		status := "pending"
		if obj["data_status"].(string) == "pending" {
			status = "merged"
		}
		exists, errForExist := cfg.existsIdInDatabase("user_tables", idUUID)
		// log.Println("data exist: ", exists)
		log.Println("data errForExist: ", errForExist)
		// log.Println("data ColumnsInTable: ", exists)

		if !exists {
			user_table, err := cfg.DB.CreateUserTable(r.Context(), database.CreateUserTableParams{
				ID:         idUUID,
				UserID:     userIdUUID,
				TableName:  obj["table_name"].(string),
				CreatedAt:  tCreated,
				UpdatedAt:  tUpdated,
				DataStatus: status,
			})
			if err != nil {
				fmt.Println("invalid user_table:", err)
			}
			userTables = append(userTables, UserTableParams{
				ID:             user_table.ID,
				UserID:         user_table.UserID,
				TableName:      user_table.TableName,
				ColumnsInTable: user_table.ColumnsInTable,
				CreatedAt:      user_table.CreatedAt,
				UpdatedAt:      user_table.UpdatedAt,
				DeletedAt:      user_table.DeletedAt,
				DataStatus:     user_table.DataStatus,
			})
			// log.Println("data user_table: ", user_table)

		} else {

			columnsRaw := pqtype.NullRawMessage{
				RawMessage: json.RawMessage(obj["columns_in_table"].(string)),
				Valid:      true,
			}
			user_table, err := cfg.DB.PutColumnsInfoWithTableId(r.Context(), database.PutColumnsInfoWithTableIdParams{
				ColumnsInTable: columnsRaw,
				UpdatedAt:      tUpdated,
				DataStatus:     status,
				ID:             idUUID,
			})
			if err != nil {
				fmt.Println("invalid user_table for put columns", err)
			}
			userTables = append(userTables, UserTableParams{
				ID:             user_table.ID,
				UserID:         user_table.UserID,
				TableName:      user_table.TableName,
				ColumnsInTable: user_table.ColumnsInTable,
				CreatedAt:      user_table.CreatedAt,
				UpdatedAt:      user_table.UpdatedAt,
				DeletedAt:      user_table.DeletedAt,
				DataStatus:     user_table.DataStatus,
			})
			log.Println("data user_table for updata: ", user_table)
		}
	}
	data := SQLiteDatabases{
		UserTables: userTables,
	}
	respondWithJson(w, http.StatusOK, data)
}

func printNullRaw(m pqtype.NullRawMessage) {
	if !m.Valid || m.RawMessage == nil {
		fmt.Println("null oder ungültig")
		return
	}

	var v interface{}
	if err := json.Unmarshal(m.RawMessage, &v); err == nil {
		out, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(out))
		return
	}

	// Letzter Fallback: rohe Bytes als String
	fmt.Println(string(m.RawMessage))
}
