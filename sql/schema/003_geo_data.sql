-- +goose Up
CREATE TABLE geo_data (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    properties JSONB,
    color TEXT,
    project_id UUID REFERENCES projects(id),
    geometry_data JSONB,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL
);
-- +goose Down
DROP TABLE geo_data;