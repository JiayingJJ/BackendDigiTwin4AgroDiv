-- +goose Up
CREATE TABLE projects (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    creator_id UUID NOT NULL REFERENCES users(id),
    members JSONB,
    geo_ids JSONB,
    description TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL
);
-- +goose Down
DROP TABLE projects;