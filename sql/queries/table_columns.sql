-- name: GetAllTABLECOLUMNS :many
SELECT * FROM table_columns;

-- name: CreateColumns :one
INSERT INTO table_columns (table_id, columns, created_at, updated_at, deleted_at)
VALUES($1, $2, $3, $4, $5)
RETURNING *;


-- name: GetColumnsWithTableId :one
SELECT * FROM table_columns WHERE table_id = $1;