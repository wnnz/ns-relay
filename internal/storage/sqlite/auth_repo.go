package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_users`).Scan(&n)
	return n, err
}

func (s *Store) CreateAdmin(ctx context.Context, username, passwordHash string) (storage.AdminUser, error) {
	var u storage.AdminUser
	var createdRaw, updatedRaw string
	now := formatTime(time.Now())
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO admin_users (username, password_hash, created_at, updated_at)
		SELECT ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM admin_users)
		RETURNING id, username, password_hash, created_at, updated_at
	`, username, passwordHash, now, now).Scan(&u.ID, &u.Username, &u.PasswordHash, &createdRaw, &updatedRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return u, storage.ErrConflict
	}
	if err != nil {
		return u, err
	}
	u.CreatedAt = parseTime(createdRaw)
	u.UpdatedAt = parseTime(updatedRaw)
	return u, nil
}

func (s *Store) GetAdminByUsername(ctx context.Context, username string) (storage.AdminUser, error) {
	var u storage.AdminUser
	var createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM admin_users
		WHERE username = ?
	`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &createdRaw, &updatedRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return u, storage.ErrNotFound
	}
	if err != nil {
		return u, err
	}
	u.CreatedAt = parseTime(createdRaw)
	u.UpdatedAt = parseTime(updatedRaw)
	return u, nil
}

func (s *Store) GetAdminByID(ctx context.Context, id int64) (storage.AdminUser, error) {
	var u storage.AdminUser
	var createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM admin_users
		WHERE id = ?
	`, id).Scan(&u.ID, &u.Username, &u.PasswordHash, &createdRaw, &updatedRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return u, storage.ErrNotFound
	}
	if err != nil {
		return u, err
	}
	u.CreatedAt = parseTime(createdRaw)
	u.UpdatedAt = parseTime(updatedRaw)
	return u, nil
}

func (s *Store) UpdateAdminPassword(ctx context.Context, id int64, passwordHash string) error {
	now := formatTime(time.Now())
	res, err := s.db.ExecContext(ctx, `UPDATE admin_users SET password_hash = ?, updated_at = ? WHERE id = ?`, passwordHash, now, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, sess storage.GateSession) error {
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO gate_sessions (token_hash, user_id, expires_at, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, sess.TokenHash, sess.UserID, formatTime(sess.ExpiresAt), sess.UserAgent, now)
	return err
}

func (s *Store) GetSession(ctx context.Context, tokenHash string) (storage.GateSession, error) {
	var sess storage.GateSession
	var expiresRaw, createdRaw string
	err := s.db.QueryRowContext(ctx, `
		SELECT token_hash, user_id, expires_at, user_agent, created_at
		FROM gate_sessions
		WHERE token_hash = ?
	`, tokenHash).Scan(&sess.TokenHash, &sess.UserID, &expiresRaw, &sess.UserAgent, &createdRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return sess, storage.ErrNotFound
	}
	if err != nil {
		return sess, err
	}
	sess.ExpiresAt = parseTime(expiresRaw)
	sess.CreatedAt = parseTime(createdRaw)
	return sess, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM gate_sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteOtherSessions(ctx context.Context, userID int64, keepTokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM gate_sessions WHERE user_id = ? AND token_hash <> ?`, userID, keepTokenHash)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM gate_sessions WHERE expires_at < ?`, formatTime(time.Now()))
	return err
}
