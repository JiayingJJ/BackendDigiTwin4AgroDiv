package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
)

type ColumnDef struct {
	Id             uuid.UUID                `json:"id"`
	Name           string                   `json:"name"`
	Type           string                   `json:"type"`
	Position       int                      `json:"position"`
	Hint           string                   `json:"hint"`
	AdditionalInfo []map[string]interface{} `json:"additional_info"`
}
type ColumnValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
