package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"time"
	"database/sql"
)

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
	ID     uuid.UUID `json:"id"`
	UserID string    `json:"userid"`
}
type UserParams struct {
	ID    uuid.UUID
	Name  string
	Email string
}
type UserTableParams struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	TableName      string
	ColumnsInTable pqtype.NullRawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      sql.NullTime
	DataStatus     sql.NullString
}
type GeoDataParams struct {
	ID           uuid.UUID
	TableID      uuid.NullUUID
	ColumnID     uuid.NullUUID
	Properties   pqtype.NullRawMessage
	GeometryData pqtype.NullRawMessage
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    sql.NullTime
	DataStatus   sql.NullString
}
