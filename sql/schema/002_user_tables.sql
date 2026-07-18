-- +goose Up
CREATE TABLE user_tables (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    table_name TEXT NOT NULL,
    project_id TEXT, 
    columns_in_table JSONB,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL
);
-- +goose Down
DROP TABLE user_tables;