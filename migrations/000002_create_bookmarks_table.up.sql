CREATE TABLE IF NOT EXISTS bookmarks (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL,
    code        TEXT NOT NULL,
    url         TEXT NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ,
    updated_at  TIMESTAMPTZ,
    CONSTRAINT uni_bookmarks_code UNIQUE (code),
    CONSTRAINT fk_bookmarks_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_user_id ON bookmarks (user_id);
