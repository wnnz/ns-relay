package memory

import (
	"context"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertWebPushSub(_ context.Context, sub storage.WebPushSubscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.webPushSubs[sub.Endpoint]; ok {
		sub.ID = existing.ID
		sub.CreatedAt = existing.CreatedAt
	} else {
		sub.ID = s.nextID
		s.nextID++
		sub.CreatedAt = time.Now()
	}
	s.webPushSubs[sub.Endpoint] = sub
	return nil
}

func (s *Store) DeleteWebPushSub(_ context.Context, endpoint string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.webPushSubs, endpoint)
	return nil
}

func (s *Store) ListWebPushSubs(context.Context) ([]storage.WebPushSubscription, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]storage.WebPushSubscription, 0, len(s.webPushSubs))
	for _, sub := range s.webPushSubs {
		out = append(out, sub)
	}
	if len(out) > 100 {
		out = out[:100]
	}
	return out, nil
}
