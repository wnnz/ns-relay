CREATE TABLE IF NOT EXISTS admin_users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS gate_sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gate_sessions_expires_at ON gate_sessions (expires_at);

CREATE TABLE IF NOT EXISTS kv_secrets (
    key        TEXT PRIMARY KEY,
    ciphertext BYTEA NOT NULL,
    meta       JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS local_bookmarks (
    post_id    BIGINT PRIMARY KEY,
    title      TEXT NOT NULL,
    category   TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    summary    TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_local_bookmarks_created_at ON local_bookmarks (created_at DESC);

CREATE TABLE IF NOT EXISTS read_history (
    post_id   BIGINT PRIMARY KEY,
    title     TEXT NOT NULL,
    category  TEXT NOT NULL DEFAULT '',
    last_page INT NOT NULL DEFAULT 1,
    read_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_read_history_read_at ON read_history (read_at DESC);
