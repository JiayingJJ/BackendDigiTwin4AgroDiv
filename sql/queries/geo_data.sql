-- name: GetAllGeoData :many
SELECT *
FROM geo_data;
-- name: GetGeoDataWithUserColumnId :one
SELECT *
FROM geo_data
WHERE column_id = $1;
-- name: GetAllGeoDataWithTableId :many
SELECT *
FROM geo_data
WHERE table_id = $1;
-- name: CreateGeoData :one
INSERT INTO geo_data (
        id,
        table_id,
        column_id,
        user_id,
        properties,
        geometry_data,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;
-- name: UpdateGeoDataStatus :one
UPDATE geo_data
SET data_status = $1,
    updated_at = $2
WHERE id = $3
RETURNING *;
-- name: DeleteGeoDataWithId :one
UPDATE geo_data
SET deleted_at = $1,
    data_status = $2
WHERE id = $3
RETURNING *;

-- name: GetGeoDataWithUserId :many
SELECT *
FROM geo_data
WHERE user_id = $1;