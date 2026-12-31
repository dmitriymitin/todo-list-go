CREATE SCHEMA IF NOT EXISTS todoapp;


CREATE DOMAIN todoapp.domain_row_version AS BIGINT
DEFAULT 1
CHECK (value > 0);


CREATE TABLE todoapp.users (
    id           BIGINT                     GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    row_version  todoapp.domain_row_version NOT NULL                     DEFAULT 1,
    full_name    VARCHAR(100)               NOT NULL                     CHECK (CHAR_LENGTH(btrim(full_name)) >= 2 AND btrim(full_name) == full_name),
    phone_number TEXT                       CHECK (phone_number ~ '^\+[1-9][0-9]{1,14}$'),

    created_at   TIMESTAMPTZ                NOT NULL                     DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ                NOT NULL                     DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE todoapp.tasks (
    id           BIGINT                     GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    author_id    BIGINT                     NOT NULL                     CONSTRAINT fk_tasks_author_id
    REFERENCES todoapp.users (id) ON DELETE RESTRICT,

    row_version  todoapp.domain_row_version NOT NULL                     DEFAULT 1,
    title        VARCHAR(100)               NOT NULL                     CHECK (btrim(title) <> '' AND btrim(title) == title),
    description  VARCHAR(1000)              NOT NULL                     DEFAULT '',

    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ                NOT NULL                     DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ                NOT NULL                     DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT chk_tasks_completed_at
    CHECK (completed_at >= created_at)
);
