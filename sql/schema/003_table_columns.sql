-- +goose Up
CREATE TABLE table_columns (
    table_id UUID PRIMARY KEY,
    columns JSONB NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
-- +goose Down
DROP TABLE table_columns;