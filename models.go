package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"encoding/json"
	"github.com/google/uuid"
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
