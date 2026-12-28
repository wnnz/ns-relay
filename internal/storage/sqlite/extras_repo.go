package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

const (
	maxWatchRulesLimit = 200
	maxMuteRulesLimit  = 200
	maxWatchHitsLimit  = 200
)

func (s *Store) ListWatchRules(ctx context.Context) ([]storage.WatchRule, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
		FROM watch_rules
		ORDER BY id DESC
		LIMIT ?
	`, maxWatchRulesLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.WatchRule, 0)
	for rows.Next() {
		var r storage.WatchRule
		var enabledInt int
		var createdRaw, updatedRaw string
		if err := rows.Scan(&r.ID, &r.Name, &r.Category, &r.Keywords, &r.ExcludeKeywords, &enabledInt, &createdRaw, &updatedRaw); err != nil {
			return nil, err
		}
		r.Enabled = enabledInt != 0
		r.CreatedAt = parseTime(createdRaw)
		r.UpdatedAt = parseTime(updatedRaw)
		items = append(items, r)
	}
	return items, rows.Err()
}

func (s *Store) CreateWatchRule(ctx context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	var out storage.WatchRule
	var enabledInt int
	var createdRaw, updatedRaw string
	now := formatTime(time.Now())
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO watch_rules (name, category, keywords, exclude_keywords, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
	`, rule.Name, rule.Category, rule.Keywords, rule.ExcludeKeywords, boolToInt(rule.Enabled), now, now).Scan(
		&out.ID, &out.Name, &out.Category, &out.Keywords, &out.ExcludeKeywords, &enabledInt, &createdRaw, &updatedRaw,
	)
	if err != nil {
		return out, err
	}
	out.Enabled = enabledInt != 0
	out.CreatedAt = parseTime(createdRaw)
	out.UpdatedAt = parseTime(updatedRaw)
	return out, nil
}

func (s *Store) UpdateWatchRule(ctx context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	var out storage.WatchRule
	var enabledInt int
	var createdRaw, updatedRaw string
	now := formatTime(time.Now())
	err := s.db.QueryRowContext(ctx, `
		UPDATE watch_rules
		SET name = ?, category = ?, keywords = ?, exclude_keywords = ?, enabled = ?, updated_at = ?
		WHERE id = ?
		RETURNING id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
	`, rule.Name, rule.Category, rule.Keywords, rule.ExcludeKeywords, boolToInt(rule.Enabled), now, rule.ID).Scan(
		&out.ID, &out.Name, &out.Category, &out.Keywords, &out.ExcludeKeywords, &enabledInt, &createdRaw, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return out, storage.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	out.Enabled = enabledInt != 0
	out.CreatedAt = parseTime(createdRaw)
	out.UpdatedAt = parseTime(updatedRaw)
	return out, nil
}

func (s *Store) DeleteWatchRule(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM watch_rules WHERE id = ?`, id)
	return err
}

func (s *Store) RecordWatchHit(ctx context.Context, hit storage.WatchHit) (bool, error) {
	now := formatTime(time.Now())
	res, err := s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO watch_hits (rule_id, post_id, title, category, author, notified, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, hit.RuleID, hit.PostID, hit.Title, hit.Category, hit.Author, boolToInt(hit.Notified), now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		s.pruneWatchHits(ctx)
		return true, nil
	}
	return false, nil
}

func (s *Store) pruneWatchHits(ctx context.Context) {
	var cutoffID int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM watch_hits ORDER BY id DESC LIMIT 1 OFFSET ?
	`, maxWatchHitsLimit).Scan(&cutoffID)
	if errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		log.Printf("[sqlite] prune watch_hits cutoff error: %v", err)
		return
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM watch_hits WHERE id <= ?`, cutoffID); err != nil {
		log.Printf("[sqlite] prune watch_hits delete error: %v", err)
	}
}

func (s *Store) MarkWatchHitNotified(ctx context.Context, ruleID, postID int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE watch_hits SET notified = 1
		WHERE rule_id = ? AND post_id = ?
	`, ruleID, postID)
	return err
}

func (s *Store) ListWatchHits(ctx context.Context, limit int) ([]storage.WatchHit, error) {
	if limit <= 0 {
		limit = 30
	} else if limit > maxWatchHitsLimit {
		limit = maxWatchHitsLimit
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT h.id, h.rule_id, COALESCE(r.name, ''), h.post_id, h.title, h.category, h.author, h.notified, h.created_at
		FROM watch_hits h
		LEFT JOIN watch_rules r ON r.id = h.rule_id
		ORDER BY h.id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.WatchHit, 0, limit)
	for rows.Next() {
		var h storage.WatchHit
		var notifiedInt int
		var createdRaw string
		if err := rows.Scan(&h.ID, &h.RuleID, &h.RuleName, &h.PostID, &h.Title, &h.Category, &h.Author, &notifiedInt, &createdRaw); err != nil {
			return nil, err
		}
		h.Notified = notifiedInt != 0
		h.CreatedAt = parseTime(createdRaw)
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *Store) ListMuteRules(ctx context.Context) ([]storage.MuteRule, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, kind, pattern, created_at, updated_at
		FROM mute_rules
		ORDER BY id DESC
		LIMIT ?
	`, maxMuteRulesLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.MuteRule, 0)
	for rows.Next() {
		var m storage.MuteRule
		var createdRaw, updatedRaw string
		if err := rows.Scan(&m.ID, &m.Kind, &m.Pattern, &createdRaw, &updatedRaw); err != nil {
			return nil, err
		}
		m.CreatedAt = parseTime(createdRaw)
		m.UpdatedAt = parseTime(updatedRaw)
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Store) CreateMuteRule(ctx context.Context, kind, pattern string) (storage.MuteRule, error) {
	var m storage.MuteRule
	var createdRaw, updatedRaw string
	now := formatTime(time.Now())
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO mute_rules (kind, pattern, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (kind, pattern) DO UPDATE SET updated_at = excluded.updated_at
		RETURNING id, kind, pattern, created_at, updated_at
	`, kind, pattern, now, now).Scan(&m.ID, &m.Kind, &m.Pattern, &createdRaw, &updatedRaw)
	if err != nil {
		return m, err
	}
	m.CreatedAt = parseTime(createdRaw)
	m.UpdatedAt = parseTime(updatedRaw)
	return m, nil
}

func (s *Store) DeleteMuteRule(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM mute_rules WHERE id = ?`, id)
	return err
}
