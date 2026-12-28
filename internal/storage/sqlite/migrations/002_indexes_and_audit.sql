CREATE INDEX IF NOT EXISTS idx_gate_sessions_user_id ON gate_sessions (user_id);
DROP INDEX IF EXISTS idx_watch_hits_created_at;
CREATE INDEX IF NOT EXISTS idx_watch_hits_rule_id_id ON watch_hits (rule_id, id DESC);

ALTER TABLE admin_users ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
ALTER TABLE watch_rules ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
ALTER TABLE mute_rules ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
ALTER TABLE local_bookmarks ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';

UPDATE admin_users SET updated_at = created_at WHERE updated_at = '';
UPDATE watch_rules SET updated_at = created_at WHERE updated_at = '';
UPDATE mute_rules SET updated_at = created_at WHERE updated_at = '';
UPDATE local_bookmarks SET updated_at = created_at WHERE updated_at = '';
