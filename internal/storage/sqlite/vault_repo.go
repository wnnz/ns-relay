package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertSecret(ctx context.Context, rec storage.SecretRecord) error {
	metaBytes, err := json.Marshal(rec.Meta)
	if err != nil {
		return err
	}
	if len(metaBytes) == 0 || string(metaBytes) == "null" {
		metaBytes = []byte("{}")
	}
	now := formatTime(time.Now())
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO kv_secrets (key, ciphertext, meta, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET
			ciphertext = excluded.ciphertext,
			meta = excluded.meta,
			updated_at = excluded.updated_at
	`, rec.Key, rec.Ciphertext, string(metaBytes), now)
	return err
}

func (s *Store) GetSecret(ctx context.Context, key string) (storage.SecretRecord, error) {
	var rec storage.SecretRecord
	var rawMeta, updatedRaw string
	err := s.db.QueryRowContext(ctx, `
		SELECT key, ciphertext, meta, updated_at
		FROM kv_secrets
		WHERE key = ?
	`, key).Scan(&rec.Key, &rec.Ciphertext, &rawMeta, &updatedRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, storage.ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	rec.UpdatedAt = parseTime(updatedRaw)
	rec.Meta = map[string]any{}
	if rawMeta != "" {
		_ = json.Unmarshal([]byte(rawMeta), &rec.Meta)
	}
	return rec, nil
}

func (s *Store) DeleteSecret(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM kv_secrets WHERE key = ?`, key)
	return err
}
