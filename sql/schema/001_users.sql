-- cd sql schema
-- goose postgres "postgresql://postgres:7880@localhost:5432/datasets?sslmode=disable" up
-- psql -U postgres -d datasets -c "DROP TABLE IF EXISTS goose_db_version;"
-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL
);
-- +goose Down
DROP TABLE users;