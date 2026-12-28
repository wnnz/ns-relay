package nodeseek

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/wnnz/ns-relay/internal/vault"
)

const csrfAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// generateCSRFToken produces a 16-char alphanumeric header token matching NodeSeek's web editor.
func generateCSRFToken(length int) string {
	if length <= 0 {
		length = 16
	}
	maxIdx := big.NewInt(int64(len(csrfAlphabet)))
	var b strings.Builder
	b.Grow(length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			b.WriteByte(csrfAlphabet[i%len(csrfAlphabet)])
			continue
		}
		b.WriteByte(csrfAlphabet[n.Int64()])
	}
	return b.String()
}

// CheckIn triggers NodeSeek's official daily attendance endpoint.
func (c *Client) CheckIn(ctx context.Context, random bool) (CheckinResult, error) {
	path := fmt.Sprintf("/api/attendance?random=%t", random)
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        path,
		refererPath: "/board",
		payload:     map[string]any{},
	})
	if err != nil {
		return CheckinResult{}, err
	}
	success, _ := res["success"].(bool)
	msg, _ := res["message"].(string)
	if msg == "" {
		if success {
			msg = "签到成功"
		} else {
			msg = "今日已签到或签到未成功"
		}
	}
	gain := intFromAny(res["gain"])
	current := intFromAny(res["current"])
	if success || current > 0 || gain > 0 {
		c.syncAccountCoin(ctx, current, gain)
		c.cache.DeletePrefix("user:")
	}
	return CheckinResult{
		Success: success,
		Message: msg,
		Gain:    gain,
		Current: current,
	}, nil
}

func (c *Client) syncAccountCoin(ctx context.Context, current, gain int) {
	if c.vault == nil {
		return
	}
	creds, bound, meta, err := c.LoadCredentials(ctx)
	if err != nil || !bound {
		return
	}
	nextMeta := make(map[string]any, len(meta)+2)
	for k, v := range meta {
		nextMeta[k] = v
	}
	if current > 0 {
		nextMeta["coin"] = current
	} else if gain > 0 {
		if oldCoin, ok := nextMeta["coin"].(float64); ok && oldCoin > 0 {
			nextMeta["coin"] = int(oldCoin) + gain
		}
	}
	nextMeta["updatedAt"] = time.Now().UTC().Format(time.RFC3339)
	if err := c.vault.SaveJSON(ctx, vault.KeyNodeSeekCreds, creds, nextMeta); err != nil {
		log.Printf("sync account coin save error: %v", err)
	}
}

// CreateComment posts a Markdown reply to an existing NodeSeek post.
func (c *Client) CreateComment(ctx context.Context, postID int64, content string) (map[string]any, error) {
	content = strings.TrimSpace(content)
	if postID <= 0 || content == "" {
		return nil, newRejectedError("回复内容不能为空")
	}
	payload := map[string]any{
		"postId":  postID,
		"content": content,
		"mode":    "new-comment",
	}
	referer := fmt.Sprintf("/post-%d-1", postID)
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/content/new-comment",
		refererPath: referer,
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return nil, err
	}
	if ok, exists := res["success"].(bool); exists && !ok {
		msg, _ := res["message"].(string)
		return nil, newRejectedError(msg)
	}
	c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	c.cache.DeletePrefix("feed:")
	c.cache.DeletePrefix("user:")
	return res, nil
}

// CreateDiscussion creates a new NodeSeek discussion thread.
func (c *Client) CreateDiscussion(ctx context.Context, req NewPostRequest) (map[string]any, error) {
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	cat := NormalizeCategory(req.Category)
	if cat == "all" {
		cat = "daily"
	}
	if title == "" || content == "" {
		return nil, newRejectedError("标题与正文不能为空")
	}
	rank := req.Rank
	if rank < 0 {
		rank = 0
	}
	if rank > 6 && rank != 255 {
		rank = 6
	}
	payload := map[string]any{
		"title":    title,
		"content":  content,
		"category": cat,
		"rank":     rank,
		"mode":     "new-discussion",
	}
	if hidden := strings.TrimSpace(req.Hidden); hidden != "" {
		payload["hidden"] = hidden
	}
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/content/new-discussion",
		refererPath: "/new-discussion",
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return nil, err
	}
	if ok, exists := res["success"].(bool); exists && !ok {
		msg, _ := res["message"].(string)
		return nil, newRejectedError(msg)
	}
	c.cache.DeletePrefix("feed:all:")
	c.cache.DeletePrefix("feed:" + cat + ":")
	c.cache.Delete("rss:latest")
	c.cache.DeletePrefix("user:")
	return res, nil
}

// EditDiscussion updates the title, Markdown content, and reading rank of an existing post authored by the user.
func (c *Client) EditDiscussion(ctx context.Context, postID int64, req EditPostRequest) (map[string]any, error) {
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if postID <= 0 || title == "" || content == "" {
		return nil, newRejectedError("标题与正文不能为空")
	}
	rank := req.Rank
	if rank < 0 {
		rank = 0
	}
	if rank > 6 && rank != 255 {
		rank = 6
	}
	payload := map[string]any{
		"postId":  postID,
		"title":   title,
		"content": content,
		"rank":    rank,
		"mode":    "edit-discussion",
	}
	referer := fmt.Sprintf("/post-%d-1", postID)
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/content/edit-discussion",
		refererPath: referer,
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return nil, err
	}
	if ok, exists := res["success"].(bool); exists && !ok {
		msg, _ := res["message"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "编辑帖子失败，请确认你是该帖作者且已登录"
		}
		return nil, newRejectedError(msg)
	}
	c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	c.cache.DeletePrefix("feed:")
	c.cache.Delete("rss:latest")
	c.cache.DeletePrefix("user:")
	return res, nil
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}
