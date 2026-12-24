package vault

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage"
)

const (
	KeyNodeSeekCreds  = "nodeseek_creds"
	KeyNodeImageToken = "nodeimage_api_key"
	KeyPushConfig     = "push_config"
	KeyWebPushVAPID   = "webpush_vapid"
	KeyUpdateConfig   = "update_config"
	KeyWatchConfig    = "watch_config"
)

// Service encrypts and decrypts structured secret payloads stored in VaultRepo.
type Service struct {
	repo   storage.VaultRepo
	cipher *crypto.Cipher
}

// NewService creates a secret vault service.
func NewService(repo storage.VaultRepo, cipher *crypto.Cipher) *Service {
	return &Service{repo: repo, cipher: cipher}
}

// SaveJSON encrypts value as JSON and persists it with non-sensitive metadata.
func (s *Service) SaveJSON(ctx context.Context, key string, value any, meta map[string]any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	encrypted, err := s.cipher.Encrypt(raw)
	if err != nil {
		return err
	}
	return s.repo.UpsertSecret(ctx, storage.SecretRecord{
		Key:        key,
		Ciphertext: encrypted,
		Meta:       meta,
	})
}

// LoadJSON loads and decrypts a JSON secret into dst. Returns (false, nil) if absent.
func (s *Service) LoadJSON(ctx context.Context, key string, dst any) (bool, map[string]any, error) {
	rec, err := s.repo.GetSecret(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	plain, err := s.cipher.Decrypt(rec.Ciphertext)
	if err != nil {
		return false, nil, err
	}
	if err := json.Unmarshal(plain, dst); err != nil {
		return false, nil, err
	}
	return true, rec.Meta, nil
}

// Delete removes a stored secret key.
func (s *Service) Delete(ctx context.Context, key string) error {
	return s.repo.DeleteSecret(ctx, key)
}
