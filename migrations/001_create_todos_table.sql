-- Active: 1701997499743@@127.0.0.1@5432@todo_db


CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS todos (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    date        TIMESTAMPTZ  NOT NULL,
    done        BOOLEAN      NOT NULL DEFAULT FALSE,
    depends_on_id UUID       REFERENCES todos(id) ON DELETE RESTRICT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index on depends_on_id to speed up dependent lookups
CREATE INDEX IF NOT EXISTS idx_todos_depends_on_id ON todos(depends_on_id);

-- Index on date for ordering
CREATE INDEX IF NOT EXISTS idx_todos_date ON todos(date);