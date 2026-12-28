CREATE INDEX IF NOT EXISTS idx_gate_sessions_user_id ON gate_sessions (user_id);
DROP INDEX IF EXISTS idx_watch_hits_created_at;
CREATE INDEX IF NOT EXISTS idx_watch_hits_rule_id_id ON watch_hits (rule_id, id DESC);

ALTER TABLE admin_users ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE watch_rules ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE mute_rules ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE local_bookmarks ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
