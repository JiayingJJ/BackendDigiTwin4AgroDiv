package handlers

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type ApiConfig struct {
	DB    *database.Queries
	RawDB *sql.DB
}
type ColumnDef struct {
	Id             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	Type           string          `json:"type"`
	Position       int             `json:"position"`
	Hint           string          `json:"hint"`
	AdditionalInfo json.RawMessage `json:"additional_info"`
}
type ColumnUpdate struct {
	Id      uuid.UUID `json:"id"`
	NewName string    `json:"new_name"`
	OldName string    `json:"old_name"`
}
type ColumnValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
type InsertResponse struct {
	ID          uuid.UUID `json:"id"`
	UserTableID string    `json:"user_table_id"`
}
type UserParams struct {
	ID         uuid.UUID
	Name       string
	Email      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  sql.NullTime
	DataStatus string
}
type UserTableParams struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	TableName      string
	ProjectID      uuid.NullUUID
	ColumnsInTable pqtype.NullRawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      sql.NullTime
	DataStatus     string
}
type ProjectsParams struct {
	ID          uuid.UUID
	Name        string
	CreatorID   uuid.UUID
	Members     pqtype.NullRawMessage
	GeoIds      pqtype.NullRawMessage
	Description sql.NullString
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   sql.NullTime
	DataStatus  string
}
type GeoDataParams struct {
	ID           uuid.UUID            
	UserID       uuid.UUID            
	ProjectIds   pqtype.NullRawMessage
	Properties   pqtype.NullRawMessage
	Color        sql.NullString       
	GeometryData pqtype.NullRawMessage
	CreatedAt    time.Time            
	UpdatedAt    time.Time            
	DeletedAt    sql.NullTime         
	DataStatus   string               
}
// user_tables get database name
type UserTablesdbUserTables struct {
	ID             uuid.UUID             `json:"id"`
	UserID         uuid.UUID             `json:"user_id"`
	TableName      string                `json:"table_name"`
	ProjectID      uuid.NullUUID         `json:"project_id"`
	ColumnsInTable pqtype.NullRawMessage `json:"columns_in_table"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
	DeletedAt      sql.NullTime          `json:"deleted_at"`
	DataStatus     string                `json:"data_status"`
}

func databaseUserTablesToUserTables(dbUserTables []database.UserTable) []UserTablesdbUserTables {
	out := make([]UserTablesdbUserTables, 0, len(dbUserTables))
	for _, db := range dbUserTables {
		out = append(out, UserTablesdbUserTables{
			ID:             db.ID,
			UserID:         db.UserID,
			TableName:      db.TableName,
			ProjectID:      db.ProjectID,
			ColumnsInTable: db.ColumnsInTable,
			CreatedAt:      db.CreatedAt,
			UpdatedAt:      db.UpdatedAt,
			DeletedAt:      db.DeletedAt,
			DataStatus:     db.DataStatus,
		})
	}
	return out
}
func databaseUserTableToUserTable(dbUserTable database.UserTable) UserTablesdbUserTables {
	data := UserTablesdbUserTables{
		ID:             dbUserTable.ID,
		UserID:         dbUserTable.UserID,
		TableName:      dbUserTable.TableName,
		ProjectID:      dbUserTable.ProjectID,
		ColumnsInTable: dbUserTable.ColumnsInTable,
		CreatedAt:      dbUserTable.CreatedAt,
		UpdatedAt:      dbUserTable.UpdatedAt,
		DeletedAt:      dbUserTable.DeletedAt,
		DataStatus:     dbUserTable.DataStatus,
	}
	return data
}

type CreateUserTableParameters struct {
	UserID     uuid.UUID     `json:"user_id"`
	TableName  string        `json:"table_name"`
	ProjectId  uuid.NullUUID `json:"project_id"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
	DataStatus string        `json:"data_status"`
}
type UserColumnParameters struct {
	ColumnsInTable json.RawMessage `json:"columns_in_table"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DataStatus     string          `json:"data_status"`
}
type UserTableIdColumnParameters struct {
	ColumnsInTable json.RawMessage `json:"columns_in_table"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
type ProjectIdInUserTableParameters struct {
	ID         uuid.UUID     `json:"id"`
	ProjectID  uuid.NullUUID `json:"project_id"`
	DataStatus string        `json:"data_status"`
	UpdatedAt  time.Time     `json:"updated_at"`
}
type RemoveProjectInUserTableParameters struct {
	ID         uuid.UUID `json:"id"`
	DataStatus string    `json:"data_status"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// projects get database name
type ProjectsdbProjects struct {
	ID          uuid.UUID             `json:"id"`
	Name        string                `json:"name"`
	CreatorID   uuid.UUID             `json:"creator_id"`
	Members     pqtype.NullRawMessage `json:"members"`
	GeoIds      pqtype.NullRawMessage `json:"geo_ids"`
	Description sql.NullString        `json:"description"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	DeletedAt   sql.NullTime          `json:"deleted_at"`
	DataStatus  string                `json:"data_status"`
}

func databaseProjectsToProjects(dbProject []database.Project) []ProjectsdbProjects {
	out := make([]ProjectsdbProjects, 0, len(dbProject))
	for _, db := range dbProject {
		out = append(out, ProjectsdbProjects{
			ID:          db.ID,
			CreatorID:   db.CreatorID,
			Name:        db.Name,
			Members:     db.Members,
			GeoIds:      db.GeoIds,
			Description: db.Description,
			CreatedAt:   db.CreatedAt,
			UpdatedAt:   db.UpdatedAt,
			DeletedAt:   db.DeletedAt,
			DataStatus:  db.DataStatus,
		})
	}
	return out
}
func databaseProjectToProject(dbProject database.Project) ProjectsdbProjects {
	data := ProjectsdbProjects{
		ID:          dbProject.ID,
		CreatorID:   dbProject.CreatorID,
		Name:        dbProject.Name,
		Members:     dbProject.Members,
		GeoIds:      dbProject.GeoIds,
		Description: dbProject.Description,
		CreatedAt:   dbProject.CreatedAt,
		UpdatedAt:   dbProject.UpdatedAt,
		DeletedAt:   dbProject.DeletedAt,
		DataStatus:  dbProject.DataStatus,
	}
	return data
}

type CreateProjectsParameters struct {
	Name        string          `json:"name"`
	CreatorID   uuid.UUID       `json:"creator_id"`
	Members     json.RawMessage `json:"members"`
	GeoIds      json.RawMessage `json:"geo_ids"`
	Description string          `json:"description"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DataStatus  string          `json:"data_status"`
}

type UpdateProjectMembersParameters struct {
	Members    json.RawMessage `json:"members"`
	UpdatedAt  time.Time       `json:"updated_at"`
	DataStatus string          `json:"data_status"`
	ID         uuid.UUID       `json:"id"`
}

type UpdateProjectGeoIdsParameters struct {
	GeoIds     json.RawMessage `json:"geo_ids"`
	UpdatedAt  time.Time       `json:"updated_at"`
	DataStatus string          `json:"data_status"`
	ID         uuid.UUID       `json:"id"`
}
type UpdateProjectInfoParameters struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	DataStatus  string    `json:"data_status"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type ParametersRemoveMember struct {
	MemberId  string    `json:"member_id"`
	ProjectId uuid.UUID `json:"project_id"`
	UpdatedAt time.Time `json:"updated_at"`
}
type ParametersRemoveGeoId struct {
	GeoId     string    `json:"geo_id"`
	ProjectId uuid.UUID `json:"project_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

// geo_data get database name
type GeoDatadbGeoData struct {
	ID           uuid.UUID             `json:"id"`
	UserID       uuid.UUID             `json:"user_id"`
	ProjectIds   pqtype.NullRawMessage `json:"project_ids"`
	Properties   pqtype.NullRawMessage `json:"properties"`
	Color        sql.NullString        `json:"color"`
	GeometryData pqtype.NullRawMessage `json:"geometry_data"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
	DeletedAt    sql.NullTime          `json:"deleted_at"`
	DataStatus   string                `json:"data_status"`
}

func databaseGeoDataToGeoData(dbGeoData []database.GeoDatum) []GeoDatadbGeoData {
	out := make([]GeoDatadbGeoData, 0, len(dbGeoData))
	for _, db := range dbGeoData {
		out = append(out, GeoDatadbGeoData{
			ID:           db.ID,
			UserID:       db.UserID,
			ProjectIds:   db.ProjectIds,
			Properties:   db.Properties,
			Color:        db.Color,
			GeometryData: db.GeometryData,
			CreatedAt:    db.CreatedAt,
			UpdatedAt:    db.UpdatedAt,
			DeletedAt:    db.DeletedAt,
			DataStatus:   db.DataStatus,
		})
	}
	return out
}
func databaseGeoDateToGeoDate(dbGeoData database.GeoDatum) GeoDatadbGeoData {
	data := GeoDatadbGeoData{
		ID:           dbGeoData.ID,
		UserID:       dbGeoData.UserID,
		ProjectIds:   dbGeoData.ProjectIds,
		Properties:   dbGeoData.Properties,
		Color:        dbGeoData.Color,
		GeometryData: dbGeoData.GeometryData,
		CreatedAt:    dbGeoData.CreatedAt,
		UpdatedAt:    dbGeoData.UpdatedAt,
		DeletedAt:    dbGeoData.DeletedAt,
		DataStatus:   dbGeoData.DataStatus,
	}
	return data
}

type InsertGeoDataParameters struct {
	UserID       uuid.UUID       `json:"user_id"`
	ProjectIds   json.RawMessage `json:"project_ids"`
	Color        string          `json:"color"`
	Properties   json.RawMessage `json:"properties"`
	GeometryData json.RawMessage `json:"geometry_data"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DataStatus   string          `json:"data_status"`
}

type UpdateGeoDataPropertiesParameters struct {
	Properties json.RawMessage `json:"properties"`
	UpdatedAt  time.Time       `json:"updated_at"`
	DataStatus string          `json:"data_status"`
	ID         uuid.UUID       `json:"id"`
}
type UpdateGeoDataColorParameters struct {
	Color      string    `json:"color"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
	ID         uuid.UUID `json:"id"`
}
type RemoveColumnInGeoDataPropertiesParameters struct {
	ColumnId   uuid.UUID `json:"column_id"`
	GeoDataId  uuid.UUID `json:"geo_data_id"`
	TableID    uuid.UUID `json:"table_id"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
}
type UpdateProjectIdsInGeoDataParameters struct {
	ProjectIds json.RawMessage `json:"project_ids"`
	UpdatedAt  time.Time       `json:"updated_at"`
	DataStatus string          `json:"data_status"`
	ID         uuid.UUID       `json:"id"`
}

type ParametersRemoveProjectId struct {
	GeoId     uuid.UUID `json:"geo_id"`
	ProjectId string    `json:"project_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

// user get database name
type UserdbUser struct {
	ID         uuid.UUID    `json:"id"`
	Name       string       `json:"name"`
	Email      string       `json:"email"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
	DeletedAt  sql.NullTime `json:"deleted_at"`
	DataStatus string       `json:"data_status"`
}

func databaseUsersToUsers(dbUsers []database.User) []UserdbUser {
	out := make([]UserdbUser, 0, len(dbUsers))
	for _, db := range dbUsers {
		out = append(out, UserdbUser{
			ID:         db.ID,
			Name:       db.Name,
			Email:      db.Email,
			CreatedAt:  db.CreatedAt,
			UpdatedAt:  db.UpdatedAt,
			DeletedAt:  db.DeletedAt,
			DataStatus: db.DataStatus,
		})
	}
	return out
}
func databaseUserToUser(dbUsers database.User) UserdbUser {
	data := UserdbUser{
		ID:         dbUsers.ID,
		Name:       dbUsers.Name,
		Email:      dbUsers.Email,
		CreatedAt:  dbUsers.CreatedAt,
		UpdatedAt:  dbUsers.UpdatedAt,
		DeletedAt:  dbUsers.DeletedAt,
		DataStatus: dbUsers.DataStatus,
	}
	return data
}

type CreateUserParameters struct {
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
}

// api
type GetFileParameters struct {
	FileName string `json:"file_name"`
}
type SQLiteDatabases struct {
	User        []UserParams         `json:"user"`
	Projects    []ProjectsParams     `json:"projects"`
	UserTables  []UserTableParams    `json:"user_tables"`
	Columns     []string             `json:"columns"`
	UserColumns []UserColumn         `json:"user_columns"`
	GeoData     []GeoDataParams `json:"geo_data"`
}
type UpdateDataFromOPFSParameters struct {
	OPFSInfo json.RawMessage `json:"opfs_info"`
}

// report
type GetDataReportParameters struct {
	NotSelectedColumns json.RawMessage `json:"not_selected_columns"`
	AddGeoInfo         string          `json:"add_geo_info"`
}

type UpdateStatusParameters struct {
	ID         uuid.UUID `json:"id"`
	DataStatus string    `json:"data_status"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type DeleteParameters struct {
	DeletedAt  time.Time `json:"deleted_at"`
	DataStatus string    `json:"data_status"`
}

// user_table_id
type InsertValueInUserTableIdParameters struct {
	TableID uuid.UUID       `json:"table_id"`
	Columns json.RawMessage `json:"columns"`
}
type UpdateValueInUserTableIdParameters struct {
	TableID  uuid.UUID       `json:"table_id"`
	ColumnId string          `json:"column_id"`
	Columns  json.RawMessage `json:"columns"`
}

type UserTableIdUpdateStatusParameters struct {
	ID         uuid.UUID `json:"id"`
	TableID    uuid.UUID `json:"table_id"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
}
type DeleteUserTableIdParameters struct {
	ID         uuid.UUID `json:"id"`
	TableID    uuid.UUID `json:"table_id"`
	DeletedAt  time.Time `json:"deleted_at"`
	DataStatus string    `json:"data_status"`
}
type UpdateGeoDataIdInUserTableIdParameters struct {
	TableID    uuid.UUID `json:"table_id"`
	GeoDataId  uuid.UUID `json:"geo_data_id"`
	ColumnId   uuid.UUID `json:"column_id"`
	DataStatus string    `json:"data_status"`
	UpdatedAt  time.Time `json:"updated_at"`
}
