CREATE TABLE IF NOT EXISTS auto_checkin_config (
    id            SMALLINT PRIMARY KEY CHECK (id = 1),
    enabled       BOOLEAN NOT NULL DEFAULT FALSE,
    random_mode   BOOLEAN NOT NULL DEFAULT TRUE,
    run_hour      INT NOT NULL DEFAULT 8,
    run_minute    INT NOT NULL DEFAULT 15,
    last_run_date TEXT NOT NULL DEFAULT '',
    last_status   TEXT NOT NULL DEFAULT '',
    last_message  TEXT NOT NULL DEFAULT '',
    last_gain     INT NOT NULL DEFAULT 0,
    last_run_at   TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO auto_checkin_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS auto_checkin_logs (
    id           BIGSERIAL PRIMARY KEY,
    run_date     TEXT NOT NULL,
    trigger_type TEXT NOT NULL,
    random_mode  BOOLEAN NOT NULL,
    success      BOOLEAN NOT NULL,
    gain         INT NOT NULL DEFAULT 0,
    message      TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auto_checkin_logs_created_at ON auto_checkin_logs (created_at DESC);
