-- +goose Up
CREATE TABLE user_tables (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    name TEXT NOT NULL
);
-- +goose Down
DROP TABLE user_tables;