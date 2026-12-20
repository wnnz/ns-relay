CREATE TABLE IF NOT EXISTS watch_rules (
    id               BIGSERIAL PRIMARY KEY,
    name             TEXT NOT NULL,
    category         TEXT NOT NULL DEFAULT 'all',
    keywords         TEXT NOT NULL,
    exclude_keywords TEXT NOT NULL DEFAULT '',
    enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS watch_hits (
    id         BIGSERIAL PRIMARY KEY,
    rule_id    BIGINT NOT NULL REFERENCES watch_rules(id) ON DELETE CASCADE,
    post_id    BIGINT NOT NULL,
    title      TEXT NOT NULL,
    category   TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    notified   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (rule_id, post_id)
);

CREATE INDEX IF NOT EXISTS idx_watch_hits_created_at ON watch_hits (created_at DESC);

CREATE TABLE IF NOT EXISTS mute_rules (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('keyword', 'category', 'author')),
    pattern    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (kind, pattern)
);
