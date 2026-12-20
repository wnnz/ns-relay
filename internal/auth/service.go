package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage"
)

const (
	// SessionCookieName is the HttpOnly cookie carrying the NSRelay gate session.
	SessionCookieName = "nsrelay_session"
	sessionDuration   = 14 * 24 * time.Hour
)

var (
	ErrAlreadyInitialized = errors.New("gate admin is already initialized")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrWeakInput          = errors.New("username (3-64 chars) and password (8-72 bytes) are required")
)

// Status summarizes the gate authentication state for the current caller.
type Status struct {
	NeedsSetup    bool   `json:"needsSetup"`
	Authenticated bool   `json:"authenticated"`
	Username      string `json:"username,omitempty"`
}

// Service manages NSRelay gate administrator setup, login, logout, and sessions.
type Service struct {
	repo    storage.AuthRepo
	setupMu sync.Mutex
}

// NewService constructs an auth Service.
func NewService(repo storage.AuthRepo) *Service {
	return &Service{repo: repo}
}

// NeedsSetup returns true when no gate admin account has been created yet.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.repo.CountAdmins(ctx)
	return n == 0, err
}

// Setup creates the initial gate admin account and returns a fresh session token.
func (s *Service) Setup(ctx context.Context, username, password, userAgent string) (string, storage.AdminUser, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 64 || len(password) < 8 || len(password) > 72 {
		return "", storage.AdminUser{}, ErrWeakInput
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	needs, err := s.NeedsSetup(ctx)
	if err != nil {
		return "", storage.AdminUser{}, err
	}
	if !needs {
		return "", storage.AdminUser{}, ErrAlreadyInitialized
	}

	hash, err := crypto.HashPassword(password)
	if err != nil {
		return "", storage.AdminUser{}, err
	}
	user, err := s.repo.CreateAdmin(ctx, username, hash)
	if err != nil {
		if errors.Is(err, storage.ErrConflict) {
			return "", storage.AdminUser{}, ErrAlreadyInitialized
		}
		return "", storage.AdminUser{}, err
	}
	token, err := s.issueSession(ctx, user.ID, userAgent)
	return token, user, err
}

// Login validates credentials and returns a new session token.
func (s *Service) Login(ctx context.Context, username, password, userAgent string) (string, storage.AdminUser, error) {
	user, err := s.repo.GetAdminByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return "", storage.AdminUser{}, ErrInvalidCredentials
	}
	if !crypto.VerifyPassword(user.PasswordHash, password) {
		return "", storage.AdminUser{}, ErrInvalidCredentials
	}
	_ = s.repo.DeleteExpiredSessions(ctx)
	token, err := s.issueSession(ctx, user.ID, userAgent)
	return token, user, err
}

// ValidateToken resolves an active session token to its gate admin user.
func (s *Service) ValidateToken(ctx context.Context, rawToken string) (storage.AdminUser, error) {
	if rawToken == "" {
		return storage.AdminUser{}, ErrUnauthorized
	}
	sess, err := s.repo.GetSession(ctx, crypto.HashToken(rawToken))
	if err != nil || sess.ExpiresAt.Before(time.Now()) {
		if err == nil {
			_ = s.repo.DeleteSession(ctx, sess.TokenHash)
		}
		return storage.AdminUser{}, ErrUnauthorized
	}
	user, err := s.repo.GetAdminByID(ctx, sess.UserID)
	if err != nil {
		return storage.AdminUser{}, ErrUnauthorized
	}
	return user, nil
}

// Logout invalidates the current session token.
func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, crypto.HashToken(rawToken))
}

// ChangePassword verifies currentPassword, updates the admin password, and revokes other sessions.
func (s *Service) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string, keepRawToken ...string) error {
	if len(newPassword) < 8 || len(newPassword) > 72 {
		return ErrWeakInput
	}
	user, err := s.repo.GetAdminByID(ctx, userID)
	if err != nil {
		return ErrUnauthorized
	}
	if !crypto.VerifyPassword(user.PasswordHash, currentPassword) {
		return ErrInvalidCredentials
	}
	hash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateAdminPassword(ctx, userID, hash); err != nil {
		return err
	}
	keepHash := ""
	if len(keepRawToken) > 0 && keepRawToken[0] != "" {
		keepHash = crypto.HashToken(keepRawToken[0])
	}
	_ = s.repo.DeleteOtherSessions(ctx, userID, keepHash)
	return nil
}

func (s *Service) issueSession(ctx context.Context, userID int64, userAgent string) (string, error) {
	raw, err := crypto.GenerateToken(32)
	if err != nil {
		return "", err
	}
	sess := storage.GateSession{
		TokenHash: crypto.HashToken(raw),
		UserID:    userID,
		ExpiresAt: time.Now().Add(sessionDuration),
		UserAgent: userAgent,
	}
	if err := s.repo.CreateSession(ctx, sess); err != nil {
		return "", err
	}
	return raw, nil
}
