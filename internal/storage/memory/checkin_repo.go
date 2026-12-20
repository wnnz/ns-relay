package memory

import (
	"context"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) GetAutoCheckinConfig(context.Context) (storage.AutoCheckinConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.checkin, nil
}

func (s *Store) SaveAutoCheckinConfig(_ context.Context, cfg storage.AutoCheckinConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg.UpdatedAt = time.Now()
	s.checkin = cfg
	return nil
}

func (s *Store) AddAutoCheckinLog(_ context.Context, entry storage.AutoCheckinLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry.ID = s.nextID
	s.nextID++
	entry.CreatedAt = time.Now()
	s.checkLogs = append([]storage.AutoCheckinLog{entry}, s.checkLogs...)
	if len(s.checkLogs) > 60 {
		s.checkLogs = s.checkLogs[:60]
	}
	return nil
}

func (s *Store) ListAutoCheckinLogs(_ context.Context, limit int) ([]storage.AutoCheckinLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.checkLogs) {
		limit = len(s.checkLogs)
	}
	out := make([]storage.AutoCheckinLog, limit)
	copy(out, s.checkLogs[:limit])
	return out, nil
}
