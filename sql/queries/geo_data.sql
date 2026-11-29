-- name: GetAllGeoData :many
SELECT *
FROM geo_data;
-- name: CreateGeoData :one
INSERT INTO geo_data (
        id,
        user_id,
        properties,
        color,
        project_ids,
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
-- name: GetGeoDataWithId :one
SELECT *
FROM geo_data
WHERE id = $1;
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
-- name: RemoveColumnInGeoDataProperties :one
UPDATE geo_data AS g
SET properties = COALESCE(
        (
            SELECT jsonb_agg(elem)
            FROM jsonb_array_elements(
                    COALESCE(g.properties, '[]'::jsonb)
                ) AS t(elem)
            WHERE elem->>'column_id' IS NULL
                OR elem->>'column_id' <> sqlc.arg(column_id)::uuid::text
        ),
        '[]'::jsonb
    ),
    updated_at = sqlc.arg(updated_at),
    data_status = sqlc.arg(data_status)
WHERE g.id = sqlc.arg(geo_data_id)
RETURNING *;
-- name: AddProjectIdInGeoData :one
UPDATE geo_data
SET project_ids = COALESCE(project_ids, '[]'::jsonb) || jsonb_build_array($1::jsonb),
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: RemoveProjectIdInGeoData :one
UPDATE geo_data
SET project_ids = COALESCE(
        (
            SELECT jsonb_agg(project_id)
            FROM jsonb_array_elements(geo_data.project_ids) AS project_id
            WHERE project_id <> to_jsonb($1::text)
        ),
        '[]'::jsonb
    ),
    updated_at = $2
WHERE id = $3::uuid
RETURNING *;
-- name: UpdateGeoData :one
UPDATE geo_data
SET properties = $1,
    color = $2,
    project_ids = $3,
    geometry_data = $4,
    updated_at = $5,
    data_status = $6,
    deleted_at = $7
WHERE id = $8
RETURNING *;