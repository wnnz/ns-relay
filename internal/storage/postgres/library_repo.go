package postgres

import (
	"context"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertBookmark(ctx context.Context, item storage.Bookmark) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO local_bookmarks (post_id, title, category, author, summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (post_id) DO UPDATE SET
			title = EXCLUDED.title,
			category = EXCLUDED.category,
			author = EXCLUDED.author,
			summary = EXCLUDED.summary,
			created_at = NOW(),
			updated_at = NOW()
	`, item.PostID, item.Title, item.Category, item.Author, item.Summary)
	return err
}

func (s *Store) DeleteBookmark(ctx context.Context, postID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM local_bookmarks WHERE post_id = $1`, postID)
	return err
}

func (s *Store) IsBookmarked(ctx context.Context, postID int64) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM local_bookmarks WHERE post_id = $1)`, postID).Scan(&exists)
	return exists, err
}

func (s *Store) ListBookmarks(ctx context.Context, limit int) ([]storage.Bookmark, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 200 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx, `
		SELECT post_id, title, category, author, summary, created_at, updated_at
		FROM local_bookmarks
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []storage.Bookmark
	for rows.Next() {
		var b storage.Bookmark
		if err := rows.Scan(&b.PostID, &b.Title, &b.Category, &b.Author, &b.Summary, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (s *Store) UpsertHistory(ctx context.Context, item storage.ReadHistoryItem) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO read_history (post_id, title, category, last_page, read_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (post_id) DO UPDATE SET
			title = EXCLUDED.title,
			category = EXCLUDED.category,
			last_page = EXCLUDED.last_page,
			read_at = NOW()
	`, item.PostID, item.Title, item.Category, item.LastPage)
	return err
}

func (s *Store) ListHistory(ctx context.Context, limit int) ([]storage.ReadHistoryItem, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 200 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx, `
		SELECT post_id, title, category, last_page, read_at
		FROM read_history
		ORDER BY read_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []storage.ReadHistoryItem
	for rows.Next() {
		var h storage.ReadHistoryItem
		if err := rows.Scan(&h.PostID, &h.Title, &h.Category, &h.LastPage, &h.ReadAt); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *Store) ClearHistory(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM read_history`)
	return err
}
