-- name: GetAllUsers :many
SELECT *
FROM users;
-- name: CreateUser :one
INSERT INTO users (
        id,
        name,
        email,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7)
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
-- name: UpdateUserStatus :one
UPDATE users
SET data_status = $1,
    updated_at = $2
WHERE id = $3
RETURNING *;