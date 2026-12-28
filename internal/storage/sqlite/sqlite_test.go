package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func TestSQLiteStoreFullLifecycleAndPersistence(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "data", "nsrelay.db")

	store, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	if err := store.Ping(ctx); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	// Auth: single admin guard, password update, session CRUD & expiry cleanup
	if n, err := store.CountAdmins(ctx); err != nil || n != 0 {
		t.Fatalf("expected 0 admins, got n=%d err=%v", n, err)
	}
	admin, err := store.CreateAdmin(ctx, "admin", "hash1")
	if err != nil || admin.ID <= 0 || admin.Username != "admin" {
		t.Fatalf("CreateAdmin failed: %+v err=%v", admin, err)
	}
	if _, err := store.CreateAdmin(ctx, "second", "hash2"); !errors.Is(err, storage.ErrConflict) {
		t.Fatalf("expected ErrConflict on second admin, got %v", err)
	}
	if err := store.UpdateAdminPassword(ctx, admin.ID, "hash-updated"); err != nil {
		t.Fatalf("UpdateAdminPassword failed: %v", err)
	}
	loadedAdmin, err := store.GetAdminByUsername(ctx, "admin")
	if err != nil || loadedAdmin.PasswordHash != "hash-updated" {
		t.Fatalf("GetAdminByUsername mismatch: %+v err=%v", loadedAdmin, err)
	}
	if _, err := store.GetAdminByID(ctx, 9999); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := store.CreateSession(ctx, storage.GateSession{
		TokenHash: "tok-active", UserID: admin.ID, ExpiresAt: time.Now().Add(time.Hour), UserAgent: "ua1",
	}); err != nil {
		t.Fatalf("CreateSession active failed: %v", err)
	}
	if err := store.CreateSession(ctx, storage.GateSession{
		TokenHash: "tok-expired", UserID: admin.ID, ExpiresAt: time.Now().Add(-time.Hour), UserAgent: "ua2",
	}); err != nil {
		t.Fatalf("CreateSession expired failed: %v", err)
	}
	if err := store.DeleteExpiredSessions(ctx); err != nil {
		t.Fatalf("DeleteExpiredSessions failed: %v", err)
	}
	if _, err := store.GetSession(ctx, "tok-expired"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected expired session deleted, got %v", err)
	}
	if sess, err := store.GetSession(ctx, "tok-active"); err != nil || sess.UserID != admin.ID {
		t.Fatalf("expected active session intact, got %+v err=%v", sess, err)
	}

	// Vault
	if err := store.UpsertSecret(ctx, storage.SecretRecord{
		Key: "nodeseek", Ciphertext: []byte("enc-bytes"), Meta: map[string]any{"user": "alice"},
	}); err != nil {
		t.Fatalf("UpsertSecret failed: %v", err)
	}
	sec, err := store.GetSecret(ctx, "nodeseek")
	if err != nil || string(sec.Ciphertext) != "enc-bytes" || sec.Meta["user"] != "alice" {
		t.Fatalf("GetSecret mismatch: %+v err=%v", sec, err)
	}

	// Library
	if err := store.UpsertBookmark(ctx, storage.Bookmark{PostID: 101, Title: "T1", Category: "tech"}); err != nil {
		t.Fatalf("UpsertBookmark failed: %v", err)
	}
	if ok, err := store.IsBookmarked(ctx, 101); err != nil || !ok {
		t.Fatalf("expected post 101 bookmarked, ok=%v err=%v", ok, err)
	}
	if err := store.UpsertHistory(ctx, storage.ReadHistoryItem{PostID: 101, Title: "T1", LastPage: 2}); err != nil {
		t.Fatalf("UpsertHistory failed: %v", err)
	}

	// Auto check-in
	now := time.Now().UTC().Truncate(time.Second)
	if err := store.SaveAutoCheckinConfig(ctx, storage.AutoCheckinConfig{
		Enabled: true, Random: false, Hour: 9, Minute: 30, LastRunDate: "2026-12-21", LastRunAt: &now,
	}); err != nil {
		t.Fatalf("SaveAutoCheckinConfig failed: %v", err)
	}
	if err := store.AddAutoCheckinLog(ctx, storage.AutoCheckinLog{
		RunDate: "2026-12-21", TriggerType: "manual", Random: true, Success: true, Gain: 5, Message: "ok",
	}); err != nil {
		t.Fatalf("AddAutoCheckinLog failed: %v", err)
	}

	// Watch rules, hits deduplication, mute rules, webpush
	rule, err := store.CreateWatchRule(ctx, storage.WatchRule{
		Name: "HK GIA", Category: "trade", Keywords: "HK,GIA", Enabled: true,
	})
	if err != nil || rule.ID <= 0 {
		t.Fatalf("CreateWatchRule failed: %+v err=%v", rule, err)
	}
	rule.Keywords = "HK+GIA"
	updatedRule, err := store.UpdateWatchRule(ctx, rule)
	if err != nil || updatedRule.Keywords != "HK+GIA" {
		t.Fatalf("UpdateWatchRule failed: %+v err=%v", updatedRule, err)
	}
	inserted, err := store.RecordWatchHit(ctx, storage.WatchHit{RuleID: rule.ID, PostID: 888, Title: "HK GIA", Author: "bob"})
	if err != nil || !inserted {
		t.Fatalf("expected first watch hit inserted, got %v err=%v", inserted, err)
	}
	dup, err := store.RecordWatchHit(ctx, storage.WatchHit{RuleID: rule.ID, PostID: 888, Title: "HK GIA", Author: "bob"})
	if err != nil || dup {
		t.Fatalf("expected duplicate watch hit ignored, got %v err=%v", dup, err)
	}
	if err := store.MarkWatchHitNotified(ctx, rule.ID, 888); err != nil {
		t.Fatalf("MarkWatchHitNotified failed: %v", err)
	}
	hits, err := store.ListWatchHits(ctx, 10)
	if err != nil || len(hits) != 1 || hits[0].RuleName != "HK GIA" || !hits[0].Notified {
		t.Fatalf("unexpected watch hits: %+v err=%v", hits, err)
	}

	m1, err := store.CreateMuteRule(ctx, "keyword", "spam")
	if err != nil || m1.ID <= 0 {
		t.Fatalf("CreateMuteRule failed: %+v err=%v", m1, err)
	}
	if err := store.UpsertWebPushSub(ctx, storage.WebPushSubscription{
		Endpoint: "https://push.example/1", P256dh: "k1", AuthKey: "a1", UserAgent: "chrome",
	}); err != nil {
		t.Fatalf("UpsertWebPushSub failed: %v", err)
	}

	// Reopen database file to confirm true disk persistence across restarts.
	store.Close()
	reopened, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}
	defer reopened.Close()

	if n, err := reopened.CountAdmins(ctx); err != nil || n != 1 {
		t.Fatalf("expected persisted admin after reopen, n=%d err=%v", n, err)
	}
	cfg, err := reopened.GetAutoCheckinConfig(ctx)
	if err != nil || !cfg.Enabled || cfg.Hour != 9 || cfg.LastRunAt == nil {
		t.Fatalf("expected persisted checkin config after reopen, got %+v err=%v", cfg, err)
	}
	subs, err := reopened.ListWebPushSubs(ctx)
	if err != nil || len(subs) != 1 || subs[0].Endpoint != "https://push.example/1" {
		t.Fatalf("expected persisted webpush sub after reopen, got %+v err=%v", subs, err)
	}
}

func TestSQLiteWatchHitKeysetPruningAndAuditTimestamps(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open memory sqlite: %v", err)
	}
	defer store.Close()

	admin, err := store.CreateAdmin(ctx, "root", "hash-a")
	if err != nil || admin.UpdatedAt.IsZero() {
		t.Fatalf("expected admin UpdatedAt populated, got %+v err=%v", admin, err)
	}

	rule, err := store.CreateWatchRule(ctx, storage.WatchRule{
		Name:     "prune-test",
		Category: "trade",
		Keywords: "vps",
		Enabled:  true,
	})
	if err != nil || rule.UpdatedAt.IsZero() {
		t.Fatalf("expected rule UpdatedAt populated, got %+v err=%v", rule, err)
	}

	for i := 1; i <= 205; i++ {
		inserted, err := store.RecordWatchHit(ctx, storage.WatchHit{
			RuleID: rule.ID,
			PostID: int64(i),
			Title:  "post",
		})
		if err != nil || !inserted {
			t.Fatalf("RecordWatchHit %d failed: inserted=%v err=%v", i, inserted, err)
		}
	}

	hits, err := store.ListWatchHits(ctx, 250)
	if err != nil {
		t.Fatalf("ListWatchHits: %v", err)
	}
	if len(hits) != 200 {
		t.Fatalf("expected watch_hits pruned to 200 rows, got %d", len(hits))
	}
	if hits[0].PostID != 205 || hits[len(hits)-1].PostID != 6 {
		t.Fatalf("expected newest PostID 205..6, got first=%d last=%d", hits[0].PostID, hits[len(hits)-1].PostID)
	}
}
