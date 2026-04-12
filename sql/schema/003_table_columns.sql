-- +goose Up
CREATE TABLE table_columns (
    table_id UUID PRIMARY KEY,
    columns JSONB NOT NULL
);
-- +goose Down
DROP TABLE table_columns;