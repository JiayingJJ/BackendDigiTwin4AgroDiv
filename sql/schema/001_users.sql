-- cd sql schema
-- goose postgres "postgresql://postgres:7880@localhost:5432/datasets?sslmode=disable" up

-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL
);
-- +goose Down
DROP TABLE users;