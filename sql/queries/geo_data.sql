-- name: GetAllGeoData :many
SELECT *
FROM geo_data;
-- name: CreateGeoData :one
INSERT INTO geo_data (
        id,
        user_id,
        properties,
        color,
        geometry_data,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)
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
-- name: UpdateGeoDataProperties :one
UPDATE geo_data
SET properties = COALESCE(properties, '[]'::jsonb) || jsonb_build_array($1::jsonb),
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: UpdateGeoDataColor :one
UPDATE geo_data
SET color = $1,
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: UpdateGeoDataColorInProperties :one
UPDATE geo_data
SET properties = jsonb_set(
        COALESCE(properties, '[]'::jsonb),
        '{0,color}',
        to_jsonb($1::text),
        false
    ),
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;