-- name: GetAllGeoData :many
SELECT *
FROM geo_data;
-- name: CreateGeoData :one
INSERT INTO geo_data (
        id,
        table_id,
        properties,
        geometry_data,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;
-- name: GetGeoDataWithUserColumnId :one
SELECT *
FROM geo_data
WHERE properties = $1;
-- name: GetAllGeoDataWithTableId :many
SELECT *
FROM geo_data
WHERE table_id = $1;