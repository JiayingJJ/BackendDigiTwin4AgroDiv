package handlers

import (
	// "database/sql"
	// "encoding/json"
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	// "github.com/sqlc-dev/pqtype"
	"time"
)

// report
type GetDataReportParametersSwagger struct {
	NotSelectedColumns []byte `json:"not_selected_columns"`
	AddGeoInfo         string `json:"add_geo_info"`
}

// users
type UserdbUserSwagger struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deletedAt"`
	DataStatus string     `json:"data_status"`
}

// projects
type CreateProjectsParametersSwagger struct {
	Name        string    `json:"name"`
	CreatorID   uuid.UUID `json:"creator_id"`
	Members     []byte    `json:"members"`
	GeoIds      []byte    `json:"geo_ids"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DataStatus  string    `json:"data_status"`
}
type ProjectsdbProjectsSwagger struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	CreatorID   uuid.UUID  `json:"creator_id"`
	Members     []byte     `json:"members"`
	GeoIds      []byte     `json:"geo_ids"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
	DataStatus  string     `json:"data_status"`
}

type UpdateProjectMembersParametersSwagger struct {
	Members    []byte    `json:"members"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
	ID         uuid.UUID `json:"id"`
}
type UpdateProjectGeoIdsParametersSwagger struct {
	GeoIds     []byte    `json:"geo_ids"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
	ID         uuid.UUID `json:"id"`
}

// geodata
type GeoDatadbGeoDataSwagger struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	Properties   []byte     `json:"properties"`
	Color        string     `json:"color"`
	ProjectIds   []byte     `json:"project_ids"`
	GeometryData []byte     `json:"geometry_data"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
	DataStatus   string     `json:"data_status"`
}
type UpdateGeoDataPropertiesParametersSwagger struct {
	Properties []byte    `json:"properties"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
	ID         uuid.UUID `json:"id"`
}
type GeoDataWithTableIdSwagger struct {
	TableId string                    `json:"table_id"`
	DataGeo []GeoDatadbGeoDataSwagger `json:"data_geo"`
}

// usertables
type UserTablesdbUserTablesSwagger struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	TableName      string     `json:"table_name"`
	ProjectID      string     `json:"project_id"`
	ColumnsInTable []byte     `json:"columns_in_table"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
	DataStatus     string     `json:"data_status"`
}
type CreateUserTableParametersSwagger struct {
	UserID     uuid.UUID `json:"user_id"`
	TableName  string    `json:"table_name"`
	ProjectId  string    `json:"project_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
}

type UserColumnParametersSwagger struct {
	ColumnsInTable []byte    `json:"columns_in_table"`
	UpdatedAt      time.Time `json:"updated_at"`
	DataStatus     string    `json:"data_status"`
}
type UserTableIdColumnParametersSwagger struct {
	ColumnsInTable []byte    `json:"columns_in_table"`
	UpdatedAt      time.Time `json:"updated_at"`
}
type ProjectIdInUserTableParametersSwagger struct {
	ID         uuid.UUID `json:"id"`
	ProjectID  string    `json:"project_id"`
	DataStatus string    `json:"data_status"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type UpdateProjectIdsInGeoDataParametersSwagger struct {
	ProjectIds []byte    `json:"project_ids"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
	ID         uuid.UUID `json:"id"`
}

// api
type SQLiteDatabasesSwagger struct {
	User        []UserdbUserSwagger             `json:"user"`
	Projects    []ProjectsdbProjectsSwagger     `json:"projects"`
	UserTables  []UserTablesdbUserTablesSwagger `json:"user_tables"`
	Columns     []string                        `json:"columns"`
	UserColumns []UserColumn                    `json:"user_columns"`
	GeoData     []GeoDataWithTableIdSwagger     `json:"geo_data"`
}
type UpdateDataFromOPFSParametersSwagger struct {
	OPFSInfo []byte `json:"opfs_info"`
}

// user_table_id
type InsertValueInUserTableIdParametersSwagger struct {
	TableID uuid.UUID `json:"table_id"`
	Columns []byte    `json:"columns"`
}

type UpdateValueInUserTableIdParametersSwagger struct {
	TableID  uuid.UUID `json:"table_id"`
	ColumnId string    `json:"column_id"`
	Columns  []byte    `json:"columns"`
}
