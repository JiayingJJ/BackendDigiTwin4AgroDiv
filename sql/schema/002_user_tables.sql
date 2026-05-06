-- +goose Up
CREATE TABLE user_tables (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    table_name TEXT NOT NULL,
    columns_in_table JSONB,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    data_status TEXT
);
-- +goose Down
DROP TABLE user_tables;