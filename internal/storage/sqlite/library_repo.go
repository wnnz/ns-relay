package sqlite

import (
	"context"
	"time"

	"github.com/wnnz/ns-relay/internal/storage"
)

func (s *Store) UpsertBookmark(ctx context.Context, item storage.Bookmark) error {
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO local_bookmarks (post_id, title, category, author, summary, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (post_id) DO UPDATE SET
			title = excluded.title,
			category = excluded.category,
			author = excluded.author,
			summary = excluded.summary,
			created_at = excluded.created_at,
			updated_at = excluded.updated_at
	`, item.PostID, item.Title, item.Category, item.Author, item.Summary, now, now)
	return err
}

func (s *Store) DeleteBookmark(ctx context.Context, postID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM local_bookmarks WHERE post_id = ?`, postID)
	return err
}

func (s *Store) IsBookmarked(ctx context.Context, postID int64) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM local_bookmarks WHERE post_id = ?)`, postID).Scan(&exists)
	return exists != 0, err
}

func (s *Store) ListBookmarks(ctx context.Context, limit int) ([]storage.Bookmark, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 200 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT post_id, title, category, author, summary, created_at, updated_at
		FROM local_bookmarks
		ORDER BY created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []storage.Bookmark
	for rows.Next() {
		var b storage.Bookmark
		var createdRaw, updatedRaw string
		if err := rows.Scan(&b.PostID, &b.Title, &b.Category, &b.Author, &b.Summary, &createdRaw, &updatedRaw); err != nil {
			return nil, err
		}
		b.CreatedAt = parseTime(createdRaw)
		b.UpdatedAt = parseTime(updatedRaw)
		items = append(items, b)
	}
	return items, rows.Err()
}

func (s *Store) UpsertHistory(ctx context.Context, item storage.ReadHistoryItem) error {
	now := formatTime(time.Now())
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO read_history (post_id, title, category, last_page, read_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (post_id) DO UPDATE SET
			title = excluded.title,
			category = excluded.category,
			last_page = excluded.last_page,
			read_at = excluded.read_at
	`, item.PostID, item.Title, item.Category, item.LastPage, now)
	return err
}

func (s *Store) ListHistory(ctx context.Context, limit int) ([]storage.ReadHistoryItem, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 200 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT post_id, title, category, last_page, read_at
		FROM read_history
		ORDER BY read_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []storage.ReadHistoryItem
	for rows.Next() {
		var h storage.ReadHistoryItem
		var readRaw string
		if err := rows.Scan(&h.PostID, &h.Title, &h.Category, &h.LastPage, &readRaw); err != nil {
			return nil, err
		}
		h.ReadAt = parseTime(readRaw)
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *Store) ClearHistory(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM read_history`)
	return err
}
