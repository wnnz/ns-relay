package postgres

import (
	"context"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertWebPushSub(ctx context.Context, sub storage.WebPushSubscription) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO webpush_subscriptions (endpoint, p256dh, auth_key, user_agent)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (endpoint) DO UPDATE SET
			p256dh = EXCLUDED.p256dh,
			auth_key = EXCLUDED.auth_key,
			user_agent = EXCLUDED.user_agent
	`, sub.Endpoint, sub.P256dh, sub.AuthKey, sub.UserAgent)
	return err
}

func (s *Store) DeleteWebPushSub(ctx context.Context, endpoint string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM webpush_subscriptions WHERE endpoint = $1`, endpoint)
	return err
}

func (s *Store) ListWebPushSubs(ctx context.Context) ([]storage.WebPushSubscription, error) {
	rows, err := s.pool.Query(ctx, `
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
		if err := rows.Scan(&sub.ID, &sub.Endpoint, &sub.P256dh, &sub.AuthKey, &sub.UserAgent, &sub.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}
