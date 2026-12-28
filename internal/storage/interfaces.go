package storage

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound indicates a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// ErrConflict indicates a uniqueness or state precondition conflict.
var ErrConflict = errors.New("record conflict")

// AdminUser represents an NSRelay gate administrator account.
type AdminUser struct {
	ID           int64
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// GateSession represents an authenticated NSRelay browser session.
type GateSession struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	UserAgent string
	CreatedAt time.Time
}

// SecretRecord stores an encrypted credential payload alongside non-sensitive metadata.
type SecretRecord struct {
	Key        string
	Ciphertext []byte
	Meta       map[string]any
	UpdatedAt  time.Time
}

// Bookmark represents a locally saved NodeSeek post bookmark.
type Bookmark struct {
	PostID    int64     `json:"postId"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Author    string    `json:"author"`
	Summary   string    `json:"summary"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// ReadHistoryItem records the user's recent reading progress for a post.
type ReadHistoryItem struct {
	PostID   int64     `json:"postId"`
	Title    string    `json:"title"`
	Category string    `json:"category"`
	LastPage int       `json:"lastPage"`
	ReadAt   time.Time `json:"readAt"`
}

// AutoCheckinConfig stores persisted daily automatic check-in preferences and last run state.
type AutoCheckinConfig struct {
	Enabled     bool       `json:"enabled"`
	Random      bool       `json:"random"`
	Hour        int        `json:"hour"`
	Minute      int        `json:"minute"`
	LastRunDate string     `json:"lastRunDate,omitempty"`
	LastStatus  string     `json:"lastStatus,omitempty"`
	LastMessage string     `json:"lastMessage,omitempty"`
	LastGain    int        `json:"lastGain,omitempty"`
	LastRunAt   *time.Time `json:"lastRunAt,omitempty"`
	UpdatedAt   time.Time  `json:"updatedAt,omitempty"`
}

// AutoCheckinLog records one automatic or manual daily check-in execution.
type AutoCheckinLog struct {
	ID          int64     `json:"id"`
	RunDate     string    `json:"runDate"`
	TriggerType string    `json:"triggerType"`
	Random      bool      `json:"random"`
	Success     bool      `json:"success"`
	Gain        int       `json:"gain,omitempty"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"createdAt"`
}

// WatchRule defines a keyword monitor rule for NodeSeek posts.
type WatchRule struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Category        string    `json:"category"`
	Keywords        string    `json:"keywords"`
	ExcludeKeywords string    `json:"excludeKeywords"`
	Enabled         bool      `json:"enabled"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt,omitempty"`
}

// WatchHit records a post matched by a WatchRule.
type WatchHit struct {
	ID        int64     `json:"id"`
	RuleID    int64     `json:"ruleId"`
	RuleName  string    `json:"ruleName,omitempty"`
	PostID    int64     `json:"postId"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Author    string    `json:"author"`
	Notified  bool      `json:"notified"`
	CreatedAt time.Time `json:"createdAt"`
}

// MuteRule defines a client-side feed filter synced in PostgreSQL.
type MuteRule struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Pattern   string    `json:"pattern"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// WebPushSubscription stores one browser PushManager subscription.
type WebPushSubscription struct {
	ID        int64     `json:"id"`
	Endpoint  string    `json:"endpoint"`
	P256dh    string    `json:"p256dh"`
	AuthKey   string    `json:"authKey"`
	UserAgent string    `json:"userAgent"`
	CreatedAt time.Time `json:"createdAt"`
}

// AuthRepo manages NSRelay gate users and login sessions.
type AuthRepo interface {
	CountAdmins(ctx context.Context) (int, error)
	CreateAdmin(ctx context.Context, username, passwordHash string) (AdminUser, error)
	GetAdminByUsername(ctx context.Context, username string) (AdminUser, error)
	GetAdminByID(ctx context.Context, id int64) (AdminUser, error)
	UpdateAdminPassword(ctx context.Context, id int64, passwordHash string) error
	CreateSession(ctx context.Context, session GateSession) error
	GetSession(ctx context.Context, tokenHash string) (GateSession, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteOtherSessions(ctx context.Context, userID int64, keepTokenHash string) error
	DeleteExpiredSessions(ctx context.Context) error
}

// VaultRepo manages encrypted upstream credentials (NodeSeek cookie, NodeImage API key).
type VaultRepo interface {
	UpsertSecret(ctx context.Context, rec SecretRecord) error
	GetSecret(ctx context.Context, key string) (SecretRecord, error)
	DeleteSecret(ctx context.Context, key string) error
}

// LibraryRepo manages local bookmarks and reading history.
type LibraryRepo interface {
	UpsertBookmark(ctx context.Context, item Bookmark) error
	DeleteBookmark(ctx context.Context, postID int64) error
	IsBookmarked(ctx context.Context, postID int64) (bool, error)
	ListBookmarks(ctx context.Context, limit int) ([]Bookmark, error)
	UpsertHistory(ctx context.Context, item ReadHistoryItem) error
	ListHistory(ctx context.Context, limit int) ([]ReadHistoryItem, error)
	ClearHistory(ctx context.Context) error
}

// CheckinRepo manages persisted auto check-in configuration and history logs.
type CheckinRepo interface {
	GetAutoCheckinConfig(ctx context.Context) (AutoCheckinConfig, error)
	SaveAutoCheckinConfig(ctx context.Context, cfg AutoCheckinConfig) error
	AddAutoCheckinLog(ctx context.Context, entry AutoCheckinLog) error
	ListAutoCheckinLogs(ctx context.Context, limit int) ([]AutoCheckinLog, error)
}

// ExtrasRepo manages keyword watch rules, hit deduplication, and mute filters.
type ExtrasRepo interface {
	ListWatchRules(ctx context.Context) ([]WatchRule, error)
	CreateWatchRule(ctx context.Context, rule WatchRule) (WatchRule, error)
	UpdateWatchRule(ctx context.Context, rule WatchRule) (WatchRule, error)
	DeleteWatchRule(ctx context.Context, id int64) error
	RecordWatchHit(ctx context.Context, hit WatchHit) (bool, error)
	MarkWatchHitNotified(ctx context.Context, ruleID, postID int64) error
	ListWatchHits(ctx context.Context, limit int) ([]WatchHit, error)
	ListMuteRules(ctx context.Context) ([]MuteRule, error)
	CreateMuteRule(ctx context.Context, kind, pattern string) (MuteRule, error)
	DeleteMuteRule(ctx context.Context, id int64) error
}

// WebPushRepo manages browser Web Push subscriptions.
type WebPushRepo interface {
	UpsertWebPushSub(ctx context.Context, sub WebPushSubscription) error
	DeleteWebPushSub(ctx context.Context, endpoint string) error
	ListWebPushSubs(ctx context.Context) ([]WebPushSubscription, error)
}

// Store bundles all persistence repositories and health/lifecycle controls.
type Store interface {
	AuthRepo
	VaultRepo
	LibraryRepo
	CheckinRepo
	ExtrasRepo
	WebPushRepo
	Ping(ctx context.Context) error
	Close()
}
