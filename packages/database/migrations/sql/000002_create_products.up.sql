CREATE TYPE product_status AS ENUM ('DRAFT', 'ACTIVE', 'PUBLISHED', 'ARCHIVED');

CREATE TABLE IF NOT EXISTS products (
    id           UUID           PRIMARY KEY,
    status       product_status NOT NULL DEFAULT 'DRAFT',
    is_published BOOLEAN        NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMP,
    updated_at   TIMESTAMP
);
