-- name: GetAllProjects :many
SELECT *
FROM projects;
-- name: CreateProject :one
INSERT INTO projects (
        id,
        name,
        creator_id,
        members,
        geo_ids,
        description,
        created_at,
        updated_at,
        deleted_at,
        data_status
    )
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;
-- name: GetProjectsWithUserId :many
SELECT *
FROM projects
WHERE creator_id = $1;
-- name: GetProjectsWithId :one
SELECT *
FROM projects
WHERE id = $1;
-- name: UpdateProjectStatus :one
UPDATE projects
SET data_status = $1,
    updated_at = $2
WHERE id = $3
RETURNING *;
-- name: DeleteAProjectWithId :one
UPDATE projects
SET deleted_at = $1,
    data_status = $2
WHERE id = $3
RETURNING *;
-- name: UpdateMembersWithUserId :one
UPDATE projects
SET members = COALESCE(members, '[]'::jsonb) || jsonb_build_array($1::jsonb),
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: GetAllProjectsWithSharedFromAUser :many
SELECT *
FROM projects
WHERE members @> jsonb_build_array($1::text);
-- name: UpdateProjecInfo :one
UPDATE projects
SET name = $1,
    description = $2,
    data_status = $3,
    updated_at = $4
WHERE id = $5
RETURNING *;
-- name: RemoveMemeberWithUserId :one
UPDATE projects
SET members = COALESCE(
        (
            SELECT jsonb_agg(member)
            FROM jsonb_array_elements(projects.members) AS member
            WHERE member <> to_jsonb($1::text)
        ),
        '[]'::jsonb
    ),
    updated_at = $2
WHERE id = $3::uuid
RETURNING *;
-- name: UpdateGeoDataIds :one
UPDATE projects
SET geo_ids = COALESCE(geo_ids, '[]'::jsonb) || jsonb_build_array($1::jsonb),
    updated_at = $2,
    data_status = $3
WHERE id = $4
RETURNING *;
-- name: RemoveGeoDataWithGeoDataId :one
UPDATE projects
SET geo_ids = COALESCE(
        (
            SELECT jsonb_agg(geo_id)
            FROM jsonb_array_elements(projects.geo_ids) AS geo_id
            WHERE geo_id <> to_jsonb($1::text)
        ),
        '[]'::jsonb
    ),
    updated_at = $2
WHERE id = $3::uuid
RETURNING *;
-- name: GetGeoDataInfoFromProjectsWithShared :many
SELECT geo_ids
FROM projects
WHERE members @> jsonb_build_array($1::text);
-- name: GetProjectIdsFromProjectsWithShared :many
SELECT id
FROM projects
WHERE members @> jsonb_build_array($1::text);
-- name: GetGeoDataFromProjectsWithCreatorId :many
SELECT geo_ids
FROM projects
WHERE creator_id = $1;
-- name: GetGeoDataFromProjectsWithId :many
SELECT geo_ids
FROM projects
WHERE id = $1;
-- name: UpdateProject :one
UPDATE projects
SET name = $1,
    members = $2,
    geo_ids = $3,
    description = $4,
    data_status = $5,
    updated_at = $6,
    deleted_at = $7
WHERE id = $8
RETURNING *;