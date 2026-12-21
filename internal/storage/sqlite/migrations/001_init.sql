CREATE TABLE IF NOT EXISTS admin_users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS gate_sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_gate_sessions_expires_at ON gate_sessions (expires_at);

CREATE TABLE IF NOT EXISTS kv_secrets (
    key        TEXT PRIMARY KEY,
    ciphertext BLOB NOT NULL,
    meta       TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS local_bookmarks (
    post_id    INTEGER PRIMARY KEY,
    title      TEXT NOT NULL,
    category   TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    summary    TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_local_bookmarks_created_at ON local_bookmarks (created_at DESC);

CREATE TABLE IF NOT EXISTS read_history (
    post_id   INTEGER PRIMARY KEY,
    title     TEXT NOT NULL,
    category  TEXT NOT NULL DEFAULT '',
    last_page INTEGER NOT NULL DEFAULT 1,
    read_at   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_read_history_read_at ON read_history (read_at DESC);

CREATE TABLE IF NOT EXISTS auto_checkin_config (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    enabled       INTEGER NOT NULL DEFAULT 0,
    random_mode   INTEGER NOT NULL DEFAULT 1,
    run_hour      INTEGER NOT NULL DEFAULT 8,
    run_minute    INTEGER NOT NULL DEFAULT 15,
    last_run_date TEXT NOT NULL DEFAULT '',
    last_status   TEXT NOT NULL DEFAULT '',
    last_message  TEXT NOT NULL DEFAULT '',
    last_gain     INTEGER NOT NULL DEFAULT 0,
    last_run_at   TEXT,
    updated_at    TEXT NOT NULL DEFAULT ''
);

INSERT OR IGNORE INTO auto_checkin_config (id, updated_at) VALUES (1, '');

CREATE TABLE IF NOT EXISTS auto_checkin_logs (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    run_date     TEXT NOT NULL,
    trigger_type TEXT NOT NULL,
    random_mode  INTEGER NOT NULL,
    success      INTEGER NOT NULL,
    gain         INTEGER NOT NULL DEFAULT 0,
    message      TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_auto_checkin_logs_created_at ON auto_checkin_logs (created_at DESC);

CREATE TABLE IF NOT EXISTS watch_rules (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT NOT NULL,
    category         TEXT NOT NULL DEFAULT 'all',
    keywords         TEXT NOT NULL,
    exclude_keywords TEXT NOT NULL DEFAULT '',
    enabled          INTEGER NOT NULL DEFAULT 1,
    created_at       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS watch_hits (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_id    INTEGER NOT NULL REFERENCES watch_rules(id) ON DELETE CASCADE,
    post_id    INTEGER NOT NULL,
    title      TEXT NOT NULL,
    category   TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    notified   INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    UNIQUE (rule_id, post_id)
);

CREATE INDEX IF NOT EXISTS idx_watch_hits_created_at ON watch_hits (created_at DESC);

CREATE TABLE IF NOT EXISTS mute_rules (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    kind       TEXT NOT NULL CHECK (kind IN ('keyword', 'category', 'author')),
    pattern    TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (kind, pattern)
);

CREATE TABLE IF NOT EXISTS webpush_subscriptions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    endpoint   TEXT NOT NULL UNIQUE,
    p256dh     TEXT NOT NULL,
    auth_key   TEXT NOT NULL,
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);
