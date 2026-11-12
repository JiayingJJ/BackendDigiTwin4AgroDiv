```mermaid
erDiagram
    USERS {
        uuid id PK
        text name 
        text email
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        text data_status
    }

    USER_TABLES {
        uuid id PK
        uuid user_id FK
        uuid project_id FK
        text table_name
        jsonb columns_in_table
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        text data_status
    }

    GEO_DATA {
        uuid id PK
        uuid user_id FK
        jsonb properties
        text color
        jsonb geometry_data
        jsonb project_ids
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        text data_status
    }
    PROJECTS {
        uuid id PK
        text name
        uuid creator_id FK
        jsonb members
        text description
        jsonb geo_ids
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        text data_status
    }

    USER_TABLE_ID {
        uuid id PK
        uuid user_id FK
        uuid geo_data_id FK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        text data_status
    }
    %% Relationships
    USERS ||--o{ USER_TABLES : "owner 1:n"
    USERS ||--o{ GEO_DATA : "owner 1:n"
    USERS ||--o{ PROJECTS : "create 1:n"
    USERS ||--o{ USER_TABLE_ID : "owner 1:n"
    USER_TABLE_ID o{--o| GEO_DATA : "owner 1:n"
    PROJECTS |o--o{ USER_TABLES : "has 0..n"
```