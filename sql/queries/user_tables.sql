-- name: GetAllUserTables :many
SELECT * FROM user_tables;

-- name: CreateUserTable :one
INSERT INTO user_tables (id, user_id, name, created_at, updated_at, deleted_at)
VALUES($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserTablesWithUserId :many
SELECT * FROM user_tables WHERE user_id = $1;