package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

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
	_, err = s.pool.Exec(ctx, `
		INSERT INTO kv_secrets (key, ciphertext, meta, updated_at)
		VALUES ($1, $2, $3::jsonb, NOW())
		ON CONFLICT (key) DO UPDATE SET
			ciphertext = EXCLUDED.ciphertext,
			meta = EXCLUDED.meta,
			updated_at = NOW()
	`, rec.Key, rec.Ciphertext, string(metaBytes))
	return err
}

func (s *Store) GetSecret(ctx context.Context, key string) (storage.SecretRecord, error) {
	var rec storage.SecretRecord
	var rawMeta []byte
	err := s.pool.QueryRow(ctx, `
		SELECT key, ciphertext, meta, updated_at
		FROM kv_secrets
		WHERE key = $1
	`, key).Scan(&rec.Key, &rec.Ciphertext, &rawMeta, &rec.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return rec, storage.ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	rec.Meta = map[string]any{}
	if len(rawMeta) > 0 {
		_ = json.Unmarshal(rawMeta, &rec.Meta)
	}
	return rec, nil
}

func (s *Store) DeleteSecret(ctx context.Context, key string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM kv_secrets WHERE key = $1`, key)
	return err
}
