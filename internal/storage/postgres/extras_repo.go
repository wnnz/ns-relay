package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"

	"github.com/wnnz/ns-relay/internal/storage"
)

const (
	maxWatchRulesLimit = 200
	maxMuteRulesLimit  = 200
	maxWatchHitsLimit  = 200
)

func (s *Store) ListWatchRules(ctx context.Context) ([]storage.WatchRule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
		FROM watch_rules
		ORDER BY id DESC
		LIMIT $1
	`, maxWatchRulesLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.WatchRule, 0)
	for rows.Next() {
		var r storage.WatchRule
		if err := rows.Scan(&r.ID, &r.Name, &r.Category, &r.Keywords, &r.ExcludeKeywords, &r.Enabled, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func (s *Store) CreateWatchRule(ctx context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	var out storage.WatchRule
	err := s.pool.QueryRow(ctx, `
		INSERT INTO watch_rules (name, category, keywords, exclude_keywords, enabled, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
	`, rule.Name, rule.Category, rule.Keywords, rule.ExcludeKeywords, rule.Enabled).Scan(
		&out.ID, &out.Name, &out.Category, &out.Keywords, &out.ExcludeKeywords, &out.Enabled, &out.CreatedAt, &out.UpdatedAt,
	)
	return out, err
}

func (s *Store) UpdateWatchRule(ctx context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	var out storage.WatchRule
	err := s.pool.QueryRow(ctx, `
		UPDATE watch_rules
		SET name = $2, category = $3, keywords = $4, exclude_keywords = $5, enabled = $6, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, category, keywords, exclude_keywords, enabled, created_at, updated_at
	`, rule.ID, rule.Name, rule.Category, rule.Keywords, rule.ExcludeKeywords, rule.Enabled).Scan(
		&out.ID, &out.Name, &out.Category, &out.Keywords, &out.ExcludeKeywords, &out.Enabled, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, storage.ErrNotFound
	}
	return out, err
}

func (s *Store) DeleteWatchRule(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM watch_rules WHERE id = $1`, id)
	return err
}

func (s *Store) RecordWatchHit(ctx context.Context, hit storage.WatchHit) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO watch_hits (rule_id, post_id, title, category, author, notified)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (rule_id, post_id) DO NOTHING
	`, hit.RuleID, hit.PostID, hit.Title, hit.Category, hit.Author, hit.Notified)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		s.pruneWatchHits(ctx)
		return true, nil
	}
	return false, nil
}

func (s *Store) pruneWatchHits(ctx context.Context) {
	var cutoffID int64
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM watch_hits ORDER BY id DESC LIMIT 1 OFFSET $1
	`, maxWatchHitsLimit).Scan(&cutoffID)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		log.Printf("[postgres] prune watch_hits cutoff error: %v", err)
		return
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM watch_hits WHERE id <= $1`, cutoffID); err != nil {
		log.Printf("[postgres] prune watch_hits delete error: %v", err)
	}
}

func (s *Store) MarkWatchHitNotified(ctx context.Context, ruleID, postID int64) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE watch_hits SET notified = TRUE
		WHERE rule_id = $1 AND post_id = $2
	`, ruleID, postID)
	return err
}

func (s *Store) ListWatchHits(ctx context.Context, limit int) ([]storage.WatchHit, error) {
	if limit <= 0 {
		limit = 30
	} else if limit > maxWatchHitsLimit {
		limit = maxWatchHitsLimit
	}
	rows, err := s.pool.Query(ctx, `
		SELECT h.id, h.rule_id, COALESCE(r.name, ''), h.post_id, h.title, h.category, h.author, h.notified, h.created_at
		FROM watch_hits h
		LEFT JOIN watch_rules r ON r.id = h.rule_id
		ORDER BY h.id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.WatchHit, 0, limit)
	for rows.Next() {
		var h storage.WatchHit
		if err := rows.Scan(&h.ID, &h.RuleID, &h.RuleName, &h.PostID, &h.Title, &h.Category, &h.Author, &h.Notified, &h.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *Store) ListMuteRules(ctx context.Context) ([]storage.MuteRule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, kind, pattern, created_at, updated_at
		FROM mute_rules
		ORDER BY id DESC
		LIMIT $1
	`, maxMuteRulesLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.MuteRule, 0)
	for rows.Next() {
		var m storage.MuteRule
		if err := rows.Scan(&m.ID, &m.Kind, &m.Pattern, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Store) CreateMuteRule(ctx context.Context, kind, pattern string) (storage.MuteRule, error) {
	var m storage.MuteRule
	err := s.pool.QueryRow(ctx, `
		INSERT INTO mute_rules (kind, pattern, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (kind, pattern) DO UPDATE SET updated_at = NOW()
		RETURNING id, kind, pattern, created_at, updated_at
	`, kind, pattern).Scan(&m.ID, &m.Kind, &m.Pattern, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (s *Store) DeleteMuteRule(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM mute_rules WHERE id = $1`, id)
	return err
}
