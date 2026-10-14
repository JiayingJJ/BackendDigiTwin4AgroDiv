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

// geodata
type GeoDatadbGeoDataSwagger struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	Properties   []byte     `json:"properties"`
	Color        string     `json:"color"`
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
