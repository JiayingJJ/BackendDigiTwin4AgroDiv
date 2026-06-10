-- name: GetAllUsers :many
SELECT *
FROM users;
-- name: CreateUser :one
INSERT INTO users (id, name, email)
VALUES($1, $2, $3)
RETURNING *;
-- name: CheckEmail :many
SELECT COUNT(*)
FROM users
WHERE email = $1;
-- name: GetUserWithEmail :one
SELECT *
FROM users
WHERE email = $1;
-- name: GetUserWithId :one
SELECT *
FROM users
WHERE id = $1;