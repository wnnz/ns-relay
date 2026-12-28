package sqlite

import (
	"context"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertWebPushSub(ctx context.Context, sub storage.WebPushSubscription) error {
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO webpush_subscriptions (endpoint, p256dh, auth_key, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (endpoint) DO UPDATE SET
			p256dh = excluded.p256dh,
			auth_key = excluded.auth_key,
			user_agent = excluded.user_agent
	`, sub.Endpoint, sub.P256dh, sub.AuthKey, sub.UserAgent, now)
	return err
}

func (s *Store) DeleteWebPushSub(ctx context.Context, endpoint string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM webpush_subscriptions WHERE endpoint = ?`, endpoint)
	return err
}

func (s *Store) ListWebPushSubs(ctx context.Context) ([]storage.WebPushSubscription, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, endpoint, p256dh, auth_key, user_agent, created_at
		FROM webpush_subscriptions
		ORDER BY id DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storage.WebPushSubscription, 0)
	for rows.Next() {
		var sub storage.WebPushSubscription
		var createdRaw string
		if err := rows.Scan(&sub.ID, &sub.Endpoint, &sub.P256dh, &sub.AuthKey, &sub.UserAgent, &createdRaw); err != nil {
			return nil, err
		}
		sub.CreatedAt = parseTime(createdRaw)
		items = append(items, sub)
	}
	return items, rows.Err()
}
