package handlers

import (
	"database/sql"
	"encoding/json"
	"github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"time"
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
	DataStatus     string
}

type UserTablesdbUserTables struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID             `json:"user_id"`
	TableName      string                `json:"table_name"`
	ColumnsInTable pqtype.NullRawMessage `json:"columns_in_table"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
	DeletedAt      sql.NullTime          `json:"deleted_at"`
	DataStatus     string        `json:"data_status"`
}

func databaseUserTablesToUserTables(dbUserTables []database.UserTable) []UserTablesdbUserTables {
	out := make([]UserTablesdbUserTables, 0, len(dbUserTables))
	for _, db := range dbUserTables {
		out = append(out, UserTablesdbUserTables{
			ID:             db.ID,
			UserID:         db.UserID,
			TableName:      db.TableName,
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
		data  := UserTablesdbUserTables{
			ID:             dbUserTable.ID,
			UserID:         dbUserTable.UserID,
			TableName:      dbUserTable.TableName,
			ColumnsInTable: dbUserTable.ColumnsInTable,
			CreatedAt:      dbUserTable.CreatedAt,
			UpdatedAt:      dbUserTable.UpdatedAt,
			DeletedAt:      dbUserTable.DeletedAt,
			DataStatus:     dbUserTable.DataStatus,
		}
	return data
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
	DataStatus   string
}
