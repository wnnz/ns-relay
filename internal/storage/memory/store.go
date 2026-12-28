package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

// Store is an in-memory storage.Store used for unit tests and local zero-DB previews.
type Store struct {
	mu        sync.RWMutex
	nextID    int64
	admins    map[int64]storage.AdminUser
	sessions  map[string]storage.GateSession
	secrets   map[string]storage.SecretRecord
	bookmarks map[int64]storage.Bookmark
	history   map[int64]storage.ReadHistoryItem
	checkin    storage.AutoCheckinConfig
	checkLogs  []storage.AutoCheckinLog
	watchRules map[int64]storage.WatchRule
	watchHits  []storage.WatchHit
	watchSeen   map[string]bool
	muteRules   map[int64]storage.MuteRule
	webPushSubs map[string]storage.WebPushSubscription
}

// New creates an empty in-memory Store.
func New() *Store {
	return &Store{
		nextID:      1,
		admins:      make(map[int64]storage.AdminUser),
		sessions:    make(map[string]storage.GateSession),
		secrets:     make(map[string]storage.SecretRecord),
		bookmarks:   make(map[int64]storage.Bookmark),
		history:     make(map[int64]storage.ReadHistoryItem),
		watchRules:  make(map[int64]storage.WatchRule),
		watchSeen:   make(map[string]bool),
		muteRules:   make(map[int64]storage.MuteRule),
		webPushSubs: make(map[string]storage.WebPushSubscription),
		checkin: storage.AutoCheckinConfig{
			Enabled: false,
			Random:  true,
			Hour:    8,
			Minute:  15,
		},
	}
}

func (s *Store) Ping(context.Context) error { return nil }
func (s *Store) Close()                     {}

func (s *Store) CountAdmins(context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.admins), nil
}

func (s *Store) CreateAdmin(_ context.Context, username, passwordHash string) (storage.AdminUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.admins) > 0 {
		return storage.AdminUser{}, storage.ErrConflict
	}
	now := time.Now()
	u := storage.AdminUser{
		ID:           s.nextID,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.nextID++
	s.admins[u.ID] = u
	return u, nil
}

func (s *Store) GetAdminByUsername(_ context.Context, username string) (storage.AdminUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.admins {
		if u.Username == username {
			return u, nil
		}
	}
	return storage.AdminUser{}, storage.ErrNotFound
}

func (s *Store) GetAdminByID(_ context.Context, id int64) (storage.AdminUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.admins[id]
	if !ok {
		return storage.AdminUser{}, storage.ErrNotFound
	}
	return u, nil
}

func (s *Store) UpdateAdminPassword(_ context.Context, id int64, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.admins[id]
	if !ok {
		return storage.ErrNotFound
	}
	u.PasswordHash = passwordHash
	u.UpdatedAt = time.Now()
	s.admins[id] = u
	return nil
}

func (s *Store) CreateSession(_ context.Context, sess storage.GateSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.CreatedAt = time.Now()
	s.sessions[sess.TokenHash] = sess
	return nil
}

func (s *Store) GetSession(_ context.Context, tokenHash string) (storage.GateSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return storage.GateSession{}, storage.ErrNotFound
	}
	return sess, nil
}

func (s *Store) DeleteSession(_ context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
	return nil
}

func (s *Store) DeleteOtherSessions(_ context.Context, userID int64, keepTokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.sessions {
		if v.UserID == userID && k != keepTokenHash {
			delete(s.sessions, k)
		}
	}
	return nil
}

func (s *Store) DeleteExpiredSessions(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.sessions {
		if v.ExpiresAt.Before(now) {
			delete(s.sessions, k)
		}
	}
	return nil
}

func (s *Store) UpsertSecret(_ context.Context, rec storage.SecretRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec.UpdatedAt = time.Now()
	cp := make([]byte, len(rec.Ciphertext))
	copy(cp, rec.Ciphertext)
	rec.Ciphertext = cp
	rec.Meta = cloneMeta(rec.Meta)
	s.secrets[rec.Key] = rec
	return nil
}

func (s *Store) GetSecret(_ context.Context, key string) (storage.SecretRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.secrets[key]
	if !ok {
		return storage.SecretRecord{}, storage.ErrNotFound
	}
	cp := make([]byte, len(rec.Ciphertext))
	copy(cp, rec.Ciphertext)
	rec.Ciphertext = cp
	rec.Meta = cloneMeta(rec.Meta)
	return rec, nil
}

func cloneMeta(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (s *Store) DeleteSecret(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.secrets, key)
	return nil
}

func (s *Store) UpsertBookmark(_ context.Context, item storage.Bookmark) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	item.CreatedAt = now
	item.UpdatedAt = now
	s.bookmarks[item.PostID] = item
	return nil
}

func (s *Store) DeleteBookmark(_ context.Context, postID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.bookmarks, postID)
	return nil
}

func (s *Store) IsBookmarked(_ context.Context, postID int64) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.bookmarks[postID]
	return ok, nil
}

func (s *Store) ListBookmarks(_ context.Context, limit int) ([]storage.Bookmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]storage.Bookmark, 0, len(s.bookmarks))
	for _, b := range s.bookmarks {
		items = append(items, b)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (s *Store) UpsertHistory(_ context.Context, item storage.ReadHistoryItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.ReadAt = time.Now()
	s.history[item.PostID] = item
	return nil
}

func (s *Store) ListHistory(_ context.Context, limit int) ([]storage.ReadHistoryItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]storage.ReadHistoryItem, 0, len(s.history))
	for _, h := range s.history {
		items = append(items, h)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ReadAt.After(items[j].ReadAt) })
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (s *Store) ClearHistory(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history = make(map[int64]storage.ReadHistoryItem)
	return nil
}
