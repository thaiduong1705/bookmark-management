CREATE TABLE IF NOT EXISTS users (
    id           UUID PRIMARY KEY,
    username     TEXT NOT NULL,
    password     TEXT NOT NULL,
    display_name TEXT,
    email        TEXT NOT NULL,
    created_at   TIMESTAMPTZ,
    updated_at   TIMESTAMPTZ,
    CONSTRAINT uni_users_username UNIQUE (username),
    CONSTRAINT uni_users_email UNIQUE (email)
);
