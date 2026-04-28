package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
	"github.com/google/uuid"
)

type ColumnDef struct {
    Id       uuid.UUID `json:"id"`
    Name     string `json:"name"`
    Type     string `json:"type"`
    Position int    `json:"position"`
    // AdditionalInfo 
}
type ColumnValue struct {
    Name     string `json:"name"`
    Value     string `json:"value"`
}

type CreateTableRequest struct {
    ID      int          `json:"id"`
    Columns []ColumnDef  `json:"columns"`
}