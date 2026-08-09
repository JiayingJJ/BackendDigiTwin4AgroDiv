-- +goose Up
CREATE TABLE user_tables (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    table_name TEXT NOT NULL,
    project_id UUID, 
    columns_in_table JSONB,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    data_status TEXT NOT NULL,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE NO ACTION,
    FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE SET NULL (project_id)

);
-- +goose Down
DROP TABLE user_tables;