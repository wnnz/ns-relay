package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM admin_users`).Scan(&n)
	return n, err
}

func (s *Store) CreateAdmin(ctx context.Context, username, passwordHash string) (storage.AdminUser, error) {
	var u storage.AdminUser
	err := s.pool.QueryRow(ctx, `
		INSERT INTO admin_users (username, password_hash)
		SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM admin_users)
		RETURNING id, username, password_hash, created_at, updated_at
	`, username, passwordHash).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, storage.ErrConflict
	}
	return u, err
}

func (s *Store) GetAdminByUsername(ctx context.Context, username string) (storage.AdminUser, error) {
	var u storage.AdminUser
	err := s.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM admin_users
		WHERE username = $1
	`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, storage.ErrNotFound
	}
	return u, err
}

func (s *Store) GetAdminByID(ctx context.Context, id int64) (storage.AdminUser, error) {
	var u storage.AdminUser
	err := s.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM admin_users
		WHERE id = $1
	`, id).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, storage.ErrNotFound
	}
	return u, err
}

func (s *Store) UpdateAdminPassword(ctx context.Context, id int64, passwordHash string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE admin_users SET password_hash = $1, updated_at = NOW() WHERE id = $2`, passwordHash, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, sess storage.GateSession) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO gate_sessions (token_hash, user_id, expires_at, user_agent)
		VALUES ($1, $2, $3, $4)
	`, sess.TokenHash, sess.UserID, sess.ExpiresAt, sess.UserAgent)
	return err
}

func (s *Store) GetSession(ctx context.Context, tokenHash string) (storage.GateSession, error) {
	var sess storage.GateSession
	err := s.pool.QueryRow(ctx, `
		SELECT token_hash, user_id, expires_at, user_agent, created_at
		FROM gate_sessions
		WHERE token_hash = $1
	`, tokenHash).Scan(&sess.TokenHash, &sess.UserID, &sess.ExpiresAt, &sess.UserAgent, &sess.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return sess, storage.ErrNotFound
	}
	return sess, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM gate_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *Store) DeleteOtherSessions(ctx context.Context, userID int64, keepTokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM gate_sessions WHERE user_id = $1 AND token_hash <> $2`, userID, keepTokenHash)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM gate_sessions WHERE expires_at < NOW()`)
	return err
}
