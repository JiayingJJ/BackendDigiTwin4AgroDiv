-- +goose Up
CREATE TABLE geo_data (
    id UUID PRIMARY KEY,
    table_id UUID,
    column_id UUID,
    user_id UUID,
    properties JSONB,
    geometry_data JSONB,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL
);
-- +goose Down
DROP TABLE geo_data;