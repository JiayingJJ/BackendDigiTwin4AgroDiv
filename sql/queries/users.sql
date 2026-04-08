-- name: GetAllUsers :many
SELECT * FROM users;

-- name: CreateUser :one
INSERT INTO users (id, name)
VALUES($1, $2)
RETURNING *;


