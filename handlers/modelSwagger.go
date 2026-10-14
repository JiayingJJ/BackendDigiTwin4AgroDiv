package handlers

import (
	// "database/sql"
	// "encoding/json"
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	// "github.com/sqlc-dev/pqtype"
	"time"
)

// api
type GetFileParametersSwagger struct {
	FileName string `json:"file_name"`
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
type CreateUserParametersSwagger struct {
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DataStatus string    `json:"data_status"`
}

// xxx.status
type UpdateStatusParametersSwagger struct {
	ID         uuid.UUID `json:"id"`
	DataStatus string    `json:"data_status"`
	UpdatedAt  time.Time `json:"updated_at"`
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
type ParametersRemoveMember struct {
	MemberId  string    `json:"member_id"`
	ProjectId uuid.UUID `json:"project_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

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
