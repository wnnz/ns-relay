package memory

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) ListWatchRules(context.Context) ([]storage.WatchRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]storage.WatchRule, 0, len(s.watchRules))
	for _, r := range s.watchRules {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

func (s *Store) CreateWatchRule(_ context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rule.ID = s.nextID
	s.nextID++
	now := time.Now()
	rule.CreatedAt = now
	rule.UpdatedAt = now
	s.watchRules[rule.ID] = rule
	return rule, nil
}

func (s *Store) UpdateWatchRule(_ context.Context, rule storage.WatchRule) (storage.WatchRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.watchRules[rule.ID]
	if !ok {
		return storage.WatchRule{}, storage.ErrNotFound
	}
	rule.CreatedAt = old.CreatedAt
	rule.UpdatedAt = time.Now()
	s.watchRules[rule.ID] = rule
	return rule, nil
}

func (s *Store) DeleteWatchRule(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.watchRules, id)
	return nil
}

func (s *Store) RecordWatchHit(_ context.Context, hit storage.WatchHit) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%d:%d", hit.RuleID, hit.PostID)
	if s.watchSeen[key] {
		return false, nil
	}
	s.watchSeen[key] = true
	hit.ID = s.nextID
	s.nextID++
	hit.CreatedAt = time.Now()
	if r, ok := s.watchRules[hit.RuleID]; ok {
		hit.RuleName = r.Name
	}
	s.watchHits = append([]storage.WatchHit{hit}, s.watchHits...)
	if len(s.watchHits) > 200 {
		s.watchHits = s.watchHits[:200]
	}
	return true, nil
}

func (s *Store) MarkWatchHitNotified(_ context.Context, ruleID, postID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.watchHits {
		if s.watchHits[i].RuleID == ruleID && s.watchHits[i].PostID == postID {
			s.watchHits[i].Notified = true
			break
		}
	}
	return nil
}

func (s *Store) ListWatchHits(_ context.Context, limit int) ([]storage.WatchHit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.watchHits) {
		limit = len(s.watchHits)
	}
	out := make([]storage.WatchHit, limit)
	copy(out, s.watchHits[:limit])
	return out, nil
}

func (s *Store) ListMuteRules(context.Context) ([]storage.MuteRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]storage.MuteRule, 0, len(s.muteRules))
	for _, m := range s.muteRules {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

func (s *Store) CreateMuteRule(_ context.Context, kind, pattern string) (storage.MuteRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for id, existing := range s.muteRules {
		if existing.Kind == kind && existing.Pattern == pattern {
			existing.UpdatedAt = now
			s.muteRules[id] = existing
			return existing, nil
		}
	}
	m := storage.MuteRule{
		ID:        s.nextID,
		Kind:      kind,
		Pattern:   pattern,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.nextID++
	s.muteRules[m.ID] = m
	return m, nil
}

func (s *Store) DeleteMuteRule(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.muteRules, id)
	return nil
}
