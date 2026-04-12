-- name: GetAllUserTables :many
SELECT * FROM user_tables;

-- name: CreateUserTable :one
INSERT INTO user_tables (id, user_id, name)
VALUES($1, $2, $3)
RETURNING *;