package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
)

type ColumnDef struct {
    Name     string `json:"name"`
    Type     string `json:"type"`
    Position string    `json:"position"`
    // AdditionalInfo 
}

type CreateTableRequest struct {
    ID      int          `json:"id"`
    Columns []ColumnDef  `json:"columns"`
}