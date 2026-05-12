-- +goose Up
CREATE TABLE geo_data (
    id UUID PRIMARY KEY,
    table_id UUID,
    column_id UUID,
    properties JSONB,
    geometry_data JSONB,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    data_status TEXT
);
-- +goose Down
DROP TABLE geo_data;