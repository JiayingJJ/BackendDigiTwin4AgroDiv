-- name: GetAllUserTables :many
SELECT *
FROM user_tables;
-- name: CreateUserTable :one
INSERT INTO user_tables (
        id,
        user_id,
        table_name,
        project_id,
        columns_in_table,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;
-- name: GetUserTablesWithUserId :many
SELECT *
FROM user_tables
WHERE user_id = $1;
-- name: GetUserTablesWithId :one
SELECT *
FROM user_tables
WHERE id = $1;
-- name: GetAllDataWithStatusInfo :many
SELECT *
FROM user_tables
WHERE data_status = $1;
-- name: PutColumnsInfoWithTableId :one
UPDATE user_tables
SET columns_in_table = $1,
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: DeleteATableWithId :one
UPDATE user_tables
SET deleted_at = $1,
    data_status = $2
WHERE id = $3
RETURNING *;
-- name: UpdateUserTableStatus :one
UPDATE user_tables
SET data_status = $1,
    updated_at = $2
WHERE id = $3
RETURNING *;
-- name: GetAllUserTablesWithProjectId :many
SELECT *
FROM user_tables
WHERE project_id = $1;
-- name: UpdateProjectIdInUserTable :one
UPDATE user_tables
SET project_id = $1,
    data_status = $2,
    updated_at = $3
WHERE id = $4
RETURNING *;
-- name: RemoveProjectFromUserTable :one
UPDATE user_tables
SET project_id = NULL,
    data_status = $1,
    updated_at = $2
WHERE id = $3
RETURNING *;
-- name: GetAllSharedUserTablesWithProjectId :many
SELECT *
FROM user_tables
WHERE project_id = $1
    AND user_id <> $2;
-- name: GetUserTablesWithProjectIdAndUserId :many
SELECT id
FROM user_tables
WHERE project_id = $1
    AND user_id = $2;
-- name: UpdateUserTablesWithId :one
UPDATE user_tables
SET table_name = $1,
    project_id = $2,
    columns_in_table = $3,
    data_status = $4,
    updated_at = $5,
    deleted_at = $6
WHERE id = $7
RETURNING *;