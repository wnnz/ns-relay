package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) GetAutoCheckinConfig(ctx context.Context) (storage.AutoCheckinConfig, error) {
	cfg := storage.AutoCheckinConfig{
		Enabled: false,
		Random:  true,
		Hour:    8,
		Minute:  15,
	}
	var enabledInt, randomInt int
	var lastRunAt sql.NullString
	var updatedRaw string
	err := s.db.QueryRowContext(ctx, `
		SELECT enabled, random_mode, run_hour, run_minute,
		       last_run_date, last_status, last_message, last_gain, last_run_at, updated_at
		FROM auto_checkin_config
		WHERE id = 1
	`).Scan(
		&enabledInt, &randomInt, &cfg.Hour, &cfg.Minute,
		&cfg.LastRunDate, &cfg.LastStatus, &cfg.LastMessage, &cfg.LastGain, &lastRunAt, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	cfg.Enabled = enabledInt != 0
	cfg.Random = randomInt != 0
	if lastRunAt.Valid && lastRunAt.String != "" {
		t := parseTime(lastRunAt.String)
		if !t.IsZero() {
			cfg.LastRunAt = &t
		}
	}
	cfg.UpdatedAt = parseTime(updatedRaw)
	return cfg, nil
}

func (s *Store) SaveAutoCheckinConfig(ctx context.Context, cfg storage.AutoCheckinConfig) error {
	var lastRunAt any
	if cfg.LastRunAt != nil && !cfg.LastRunAt.IsZero() {
		lastRunAt = formatTime(*cfg.LastRunAt)
	}
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_checkin_config (
			id, enabled, random_mode, run_hour, run_minute,
			last_run_date, last_status, last_message, last_gain, last_run_at, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			enabled = excluded.enabled,
			random_mode = excluded.random_mode,
			run_hour = excluded.run_hour,
			run_minute = excluded.run_minute,
			last_run_date = excluded.last_run_date,
			last_status = excluded.last_status,
			last_message = excluded.last_message,
			last_gain = excluded.last_gain,
			last_run_at = excluded.last_run_at,
			updated_at = excluded.updated_at
	`, boolToInt(cfg.Enabled), boolToInt(cfg.Random), cfg.Hour, cfg.Minute,
		cfg.LastRunDate, cfg.LastStatus, cfg.LastMessage, cfg.LastGain, lastRunAt, now)
	return err
}

func (s *Store) AddAutoCheckinLog(ctx context.Context, entry storage.AutoCheckinLog) error {
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_checkin_logs (run_date, trigger_type, random_mode, success, gain, message, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, entry.RunDate, entry.TriggerType, boolToInt(entry.Random), boolToInt(entry.Success), entry.Gain, entry.Message, now)
	if err != nil {
		return err
	}
	_, _ = s.db.ExecContext(ctx, `
		DELETE FROM auto_checkin_logs
		WHERE id NOT IN (SELECT id FROM auto_checkin_logs ORDER BY id DESC LIMIT 60)
	`)
	return nil
}

func (s *Store) ListAutoCheckinLogs(ctx context.Context, limit int) ([]storage.AutoCheckinLog, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, run_date, trigger_type, random_mode, success, gain, message, created_at
		FROM auto_checkin_logs
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.AutoCheckinLog, 0, limit)
	for rows.Next() {
		var l storage.AutoCheckinLog
		var randomInt, successInt int
		var createdRaw string
		if err := rows.Scan(&l.ID, &l.RunDate, &l.TriggerType, &randomInt, &successInt, &l.Gain, &l.Message, &createdRaw); err != nil {
			return nil, err
		}
		l.Random = randomInt != 0
		l.Success = successInt != 0
		l.CreatedAt = parseTime(createdRaw)
		items = append(items, l)
	}
	return items, rows.Err()
}
