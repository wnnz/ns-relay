package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) GetAutoCheckinConfig(ctx context.Context) (storage.AutoCheckinConfig, error) {
	cfg := storage.AutoCheckinConfig{
		Enabled: false,
		Random:  true,
		Hour:    8,
		Minute:  15,
	}
	err := s.pool.QueryRow(ctx, `
		SELECT enabled, random_mode, run_hour, run_minute,
		       last_run_date, last_status, last_message, last_gain, last_run_at, updated_at
		FROM auto_checkin_config
		WHERE id = 1
	`).Scan(
		&cfg.Enabled, &cfg.Random, &cfg.Hour, &cfg.Minute,
		&cfg.LastRunDate, &cfg.LastStatus, &cfg.LastMessage, &cfg.LastGain, &cfg.LastRunAt, &cfg.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return cfg, nil
	}
	return cfg, err
}

func (s *Store) SaveAutoCheckinConfig(ctx context.Context, cfg storage.AutoCheckinConfig) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auto_checkin_config (
			id, enabled, random_mode, run_hour, run_minute,
			last_run_date, last_status, last_message, last_gain, last_run_at, updated_at
		) VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			random_mode = EXCLUDED.random_mode,
			run_hour = EXCLUDED.run_hour,
			run_minute = EXCLUDED.run_minute,
			last_run_date = EXCLUDED.last_run_date,
			last_status = EXCLUDED.last_status,
			last_message = EXCLUDED.last_message,
			last_gain = EXCLUDED.last_gain,
			last_run_at = EXCLUDED.last_run_at,
			updated_at = NOW()
	`, cfg.Enabled, cfg.Random, cfg.Hour, cfg.Minute,
		cfg.LastRunDate, cfg.LastStatus, cfg.LastMessage, cfg.LastGain, cfg.LastRunAt)
	return err
}

func (s *Store) AddAutoCheckinLog(ctx context.Context, entry storage.AutoCheckinLog) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auto_checkin_logs (run_date, trigger_type, random_mode, success, gain, message)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, entry.RunDate, entry.TriggerType, entry.Random, entry.Success, entry.Gain, entry.Message)
	if err != nil {
		return err
	}
	// Keep table compact by retaining the latest 60 logs.
	_, _ = s.pool.Exec(ctx, `
		DELETE FROM auto_checkin_logs
		WHERE id NOT IN (SELECT id FROM auto_checkin_logs ORDER BY id DESC LIMIT 60)
	`)
	return nil
}

func (s *Store) ListAutoCheckinLogs(ctx context.Context, limit int) ([]storage.AutoCheckinLog, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, run_date, trigger_type, random_mode, success, gain, message, created_at
		FROM auto_checkin_logs
		ORDER BY id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.AutoCheckinLog, 0, limit)
	for rows.Next() {
		var l storage.AutoCheckinLog
		if err := rows.Scan(&l.ID, &l.RunDate, &l.TriggerType, &l.Random, &l.Success, &l.Gain, &l.Message, &l.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}
