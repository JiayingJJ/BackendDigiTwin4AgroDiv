-- name: GetAllCropData :many
SELECT * FROM crop_data;

-- name: GetCropWithLabel :many
SELECT * FROM crop_data WHERE label = $1;