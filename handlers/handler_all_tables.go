package handlers

import (
	"bytes"
	"database/sql"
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
		// if !p.DeletedAt.Valid {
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
		// }
	}
	// GetAllProjectsWithSharedFromAUser
	projects_data_shared, err := cfg.DB.GetAllProjectsWithSharedFromAUser(r.Context(), user_id)
	for _, p := range projects_data_shared {
		// if !p.DeletedAt.Valid {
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
		// }
	}
	// Get All Tables from a UserId
	userTablesids := cfg.fetchUserTables(user_id, w, r)
	for _, id := range userTablesids {
		idUuid, err := uuid.Parse(id)
		if err != nil {
			return
		}
		user_tables, err := cfg.DB.GetUserTablesWithId(r.Context(), idUuid)
		// if !user_tables.DeletedAt.Valid {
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
		// }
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
	ut, ok_ut := info["user_tables"]
	projects, ok_projects := info["projects"]
	user_table_id, ok_user_table_id := info["user_table_id"]
	geo_data, ok_geo_data := info["geo_data"]

	if !ok_ut || ut == nil {
		log.Println("user_tables fehlt oder ist null")
		return
	}
	if !ok_projects || projects == nil {
		log.Println("projects fehlt oder ist null")
		return
	}
	if !ok_user_table_id || user_table_id == nil {
		log.Println("user_table_id fehlt oder ist null")
		return
	}
	if !ok_geo_data || geo_data == nil {
		log.Println("geo_data fehlt oder ist null")
		return
	}
	arr_ut, ok_ut := ut.([]interface{})
	arr_projects, ok_projects := projects.([]interface{})
	arr_user_table_id, ok_user_table_id := user_table_id.([]interface{})
	arr_geo_data, ok_geo_data := geo_data.([]interface{})

	// user_tables
	for i, item := range arr_ut {
		log.Println("data  i: ", i)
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
		tableName, _ := obj["table_name"].(string)
		projectId, _ := obj["project_id"].(string)
		projectUUID, err := uuid.Parse(projectId)
		nsProjectId := uuid.NullUUID{Valid: false}
		if err == nil && projectUUID != uuid.Nil {
			nsProjectId = uuid.NullUUID{
				UUID:  projectUUID,
				Valid: true,
			}
		}
		tCreated, err := time.Parse(time.RFC3339, obj["created_at"].(string))
		tUpdated, err := time.Parse(time.RFC3339, obj["updated_at"].(string))
		tDeleted, err := time.Parse(time.RFC3339, obj["deleted_at"].(string))
		ns := sql.NullTime{Time: tDeleted, Valid: true}

		status := "pending"
		if obj["data_status"].(string) == "pending" {
			status = "merged"
		}
		exists, errForExist := cfg.existsIdInDatabase("user_tables", idUUID)
		log.Println("data errForExist: ", errForExist)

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
		} else {
			columnsRaw := checkRawMessage(obj["columns_in_table"])
			user_table, err := cfg.DB.UpdateUserTablesWithId(r.Context(), database.UpdateUserTablesWithIdParams{
				TableName:      tableName,
				ProjectID:      nsProjectId,
				ColumnsInTable: columnsRaw,
				DataStatus:     status,
				UpdatedAt:      tUpdated,
				DeletedAt:      ns,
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
	// Projects
	for i, item := range arr_projects {
		log.Println("i UpdateProject: ", i)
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
		description := obj["description"].(string)

		nsDescription := sql.NullString{
			String: description,
			Valid:  description != "",
		}
		name, _ := obj["name"].(string)
		creatorId, _ := obj["creator_id"].(string)
		creatorIdUUID, err := uuid.Parse(creatorId)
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
		exists, errForExist := cfg.existsIdInDatabase("projects", idUUID)
		log.Println("data errForExist: ", errForExist)
		membersJSON, err := json.Marshal(obj["members"])
		if err != nil {
		}
		geoIDsJSON, err := json.Marshal(obj["geo_ids"])
		if err != nil {
		}
		var membersRaw pqtype.NullRawMessage
		var geoIdsRaw pqtype.NullRawMessage
		trimmedMembers := bytes.TrimSpace(membersJSON)
		if len(trimmedMembers) > 0 && !bytes.Equal(trimmedMembers, []byte("[]")) {
			membersRaw = pqtype.NullRawMessage{
				RawMessage: json.RawMessage(trimmedMembers),
				Valid:      true}
		} else {
			membersRaw = pqtype.NullRawMessage{
				Valid: false}
		}
		trimmedGeoIds := bytes.TrimSpace(geoIDsJSON)
		if len(trimmedGeoIds) > 0 && !bytes.Equal(trimmedGeoIds, []byte("[]")) {
			geoIdsRaw = pqtype.NullRawMessage{
				RawMessage: json.RawMessage(trimmedGeoIds),
				Valid:      true}
		} else {
			geoIdsRaw = pqtype.NullRawMessage{
				Valid: false}
		}
		if !exists {
			projectInsert, err := cfg.DB.CreateProject(r.Context(), database.CreateProjectParams{
				ID:          idUUID,
				Name:        name,
				CreatorID:   creatorIdUUID,
				Members:     membersRaw,
				GeoIds:      geoIdsRaw,
				Description: nsDescription,
				CreatedAt:   tCreated,
				UpdatedAt:   tUpdated,
				DataStatus:  status,
			})
			log.Println("project InsertProject: ", projectInsert)
			log.Println("err InsertProject: ", err)
		} else {
			deleteTime, ok := obj["deleted_at"].(string)
			if !ok {
			}
			ns := sql.NullTime{Valid: false}
			if deleteTime != "0001-01-01T00:00:00Z" && deleteTime != "" {
				t, err := time.Parse(time.RFC3339, deleteTime)
				if err != nil {
				}
				ns = sql.NullTime{
					Time:  t,
					Valid: true,
				}
			}
			project, err := cfg.DB.UpdateProject(r.Context(), database.UpdateProjectParams{
				Name:        name,
				Members:     membersRaw,
				GeoIds:      geoIdsRaw,
				Description: nsDescription,
				DataStatus:  status,
				UpdatedAt:   tUpdated,
				DeletedAt:   ns,
				ID:          idUUID,
			})
			log.Println("project UpdateProject: ", project)
			log.Println("err UpdateProject: ", err)
		}
	}
	// user_table_id
	for i, item := range arr_user_table_id {
		log.Println("i arr_user_table_id: ", i)
		obj, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		data, ok := obj["data"].([]any)
		if !ok {
			return
		}

		for key, value := range data {
			log.Println("data key user_table_id: ", key)
			m, ok := value.(map[string]any)
			if !ok {
				continue
			}
			var names []string
			var columnValues []interface{}
			var user_table_id string
			for key, val := range m {
				names = append(names, key)
				columnValues = append(columnValues, val)
				if key == "id" {
					user_table_id = val.(string)
				}
			}
			placeholders := make([]string, len(columnValues))
			for i := range placeholders {
				placeholders[i] = fmt.Sprintf("$%d", i+1)
			}
			idUUID, err := uuid.Parse(user_table_id)
			log.Println("user_table_id err: ", err)
			exists, errForExist := cfg.existsIdInDatabase(obj["name"].(string), idUUID)
			log.Println("data errForExist: ", errForExist)
			status := "pending"
			if m["data_status"] == "pending" {
				status = "merged"
			}

			if exists {
				columnValues = append(columnValues, idUUID)
				query := fmt.Sprintf(
					"UPDATE %s SET (%s) = (%s) WHERE id = $%d ",
					obj["name"],
					strings.Join(names, ", "),
					strings.Join(placeholders, ", "),
					len(columnValues),
				)
				transaktion, tErr := cfg.RawDB.Begin()
				if tErr != nil {
					log.Fatal(tErr)
				}
				_, errCreate := transaktion.Exec(query, columnValues...)
				errCommit := transaktion.Commit()
				log.Println("errCreate: ", errCreate)
				log.Println("errCommit: ", errCommit)
			} else {
				query := fmt.Sprintf(
					"INSERT INTO %s (%s) VALUES (%s)",
					obj["name"],
					strings.Join(names, ", "),
					strings.Join(placeholders, ", "),
				)
				transaktion, tErr := cfg.RawDB.Begin()
				if tErr != nil {
					log.Fatal(tErr)
				}
				_, errCreate := transaktion.Exec(query, columnValues...)

				errCommit := transaktion.Commit()
				log.Println("errCreate: ", errCreate)
				log.Println("errCommit: ", errCommit)
			}
			statusQuery := fmt.Sprintf(
				"UPDATE %s SET data_status = $1 WHERE id = $2",
				obj["name"],
			)
			log.Println("statusQuery: ", statusQuery)
			log.Println("status: ", status)
			log.Println("idUUID: ", idUUID)

			transaktion, tErr := cfg.RawDB.Begin()
			if tErr != nil {
				log.Fatal(tErr)
			}
			_, errCreate := transaktion.Exec(statusQuery, status, idUUID)

			errCommit := transaktion.Commit()
			log.Println("errCreate: ", errCreate)
			log.Println("errCommit: ", errCommit)
		}
	}
	// geo_data
	for i, item := range arr_geo_data {
		log.Println("data  i: ", i)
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
		color := obj["color"].(string)

		nsColor := sql.NullString{
			String: color,
			Valid:  color != "",
		}
		nullRawMsgProjectIds := checkRawMessage(obj["project_ids"])
		nullRawMsgGeometryData := checkRawMessage(obj["geometry_data"])
		nullRawMsgProperties := checkRawMessage(obj["properties"])
		var m map[string]any
		if nullRawMsgProperties.Valid && len(nullRawMsgProperties.RawMessage) > 0 {
			if err := json.Unmarshal(nullRawMsgProperties.RawMessage, &m); err != nil {
			}
		} else {
			if m == nil {
				m = make(map[string]any)
			}
			m["id"] = id
			m["color"] = color
			arr := []map[string]any{m}
			b, err := json.Marshal(arr)
			if err != nil {
			}
			nullRawMsgProperties.RawMessage = b
			nullRawMsgProperties.Valid = true
		}
		status := "pending"
		if obj["data_status"].(string) == "pending" {
			status = "merged"
		}
		exists, errForExist := cfg.existsIdInDatabase("geo_data", idUUID)
		log.Println("data errForExist: ", errForExist)
		if exists {
			// update
			deleteTime, ok := obj["deleted_at"].(string)
			if !ok {
			}
			ns := sql.NullTime{Valid: false}
			if deleteTime != "0001-01-01T00:00:00Z" && deleteTime != "" {
				t, err := time.Parse(time.RFC3339, deleteTime)
				if err != nil {
				}
				ns = sql.NullTime{
					Time:  t,
					Valid: true,
				}
			}
			geo_data_update, err := cfg.DB.UpdateGeoData(r.Context(), database.UpdateGeoDataParams{
				Properties:   nullRawMsgProperties,
				Color:        nsColor,
				ProjectIds:   nullRawMsgProjectIds,
				GeometryData: nullRawMsgGeometryData,
				UpdatedAt:    tUpdated,
				DataStatus:   status,
				DeletedAt:    ns,
				ID:           idUUID,
			})
			log.Println("data geo_data_update: ", geo_data_update)
			log.Println("data err: ", err)
		} else {
			geo_data, err := cfg.DB.CreateGeoData(r.Context(), database.CreateGeoDataParams{
				ID:           idUUID,
				UserID:       userIdUUID,
				ProjectIds:   nullRawMsgProjectIds,
				Properties:   nullRawMsgProperties,
				Color:        nsColor,
				GeometryData: nullRawMsgGeometryData,
				CreatedAt:    tCreated,
				UpdatedAt:    tUpdated,
				DataStatus:   status,
			})
			log.Println("data geo_data: ", geo_data)
			log.Println("data err: ", err)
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
func checkRawMessage(elem any) pqtype.NullRawMessage {
	elemJSON, err := json.Marshal(elem)
	if err != nil {
	}
	var elemRaw pqtype.NullRawMessage
	trimmedMembers := bytes.TrimSpace(elemJSON)
	if len(trimmedMembers) > 0 && !bytes.Equal(trimmedMembers, []byte("[]")) {
		elemRaw = pqtype.NullRawMessage{
			RawMessage: json.RawMessage(trimmedMembers),
			Valid:      true}
	} else {
		elemRaw = pqtype.NullRawMessage{
			Valid: false}
	}
	return elemRaw
}
