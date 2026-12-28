package nodeseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// FetchUnreadCounts queries NodeSeek's official unread-count endpoint.
func (c *Client) FetchUnreadCounts(ctx context.Context) (NotificationCounts, error) {
	body, _, status, err := c.doRequest(ctx, upstreamRequest{
		method: http.MethodGet,
		url:    c.baseURL + "/api/notification/unread-count",
		headers: map[string]string{
			"Accept":  "application/json, text/plain, */*",
			"Referer": c.baseURL + "/notification",
		},
		requireAuth: true,
	})
	if err != nil {
		return NotificationCounts{}, err
	}
	if err := checkNotificationStatus(status); err != nil {
		return NotificationCounts{}, err
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return NotificationCounts{}, nil
	}
	if err := checkNotificationJSONError(raw); err != nil {
		return NotificationCounts{}, err
	}
	return parseUnreadCounts(raw), nil
}

// FetchNotifications retrieves notification entries for reply, at, or message tabs.
func (c *Client) FetchNotifications(ctx context.Context, kind string) (NotificationResponse, error) {
	endpoint := "/api/notification/reply-to-me/list"
	switch kind {
	case "at":
		endpoint = "/api/notification/at-me/list"
	case "message":
		endpoint = "/api/notification/message/list"
	default:
		kind = "reply"
	}

	body, _, status, err := c.doRequest(ctx, upstreamRequest{
		method: http.MethodGet,
		url:    c.baseURL + endpoint,
		headers: map[string]string{
			"Accept":  "application/json, text/plain, */*",
			"Referer": c.baseURL + "/notification",
		},
		requireAuth: true,
	})
	if err != nil {
		return NotificationResponse{}, err
	}
	if err := checkNotificationStatus(status); err != nil {
		return NotificationResponse{}, err
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return NotificationResponse{Kind: kind, Items: []NotificationItem{}}, nil
	}
	if err := checkNotificationJSONError(raw); err != nil {
		return NotificationResponse{}, err
	}

	var items []NotificationItem
	if kind == "message" {
		var meUID int64
		if acc, accErr := c.AccountStatus(ctx); accErr == nil {
			meUID = acc.UID
		}
		items = parseMessageItems(raw, meUID, c.baseURL)
	} else {
		items = parseNotificationItems(raw, kind, c.baseURL)
	}

	counts, countErr := c.FetchUnreadCounts(ctx)
	if countErr != nil {
		counts = countLocalUnread(items, kind)
	}

	return NotificationResponse{
		UnreadTotal: counts.Total,
		Counts:      counts,
		Kind:        kind,
		Items:       items,
	}, nil
}

// MarkNotificationsRead marks one, several, or all notifications of a tab as viewed.
func (c *Client) MarkNotificationsRead(ctx context.Context, kind string, ids []int64, all bool) error {
	var path string
	var bodyKey string
	switch kind {
	case "at":
		path = "/api/notification/at-me/markViewed"
		bodyKey = "atMe"
	case "message":
		path = "/api/notification/message/markViewed"
		bodyKey = "messages"
	default:
		path = "/api/notification/reply-to-me/markViewed"
		bodyKey = "replys"
	}

	var payload any
	if all || len(ids) == 0 || bodyKey == "" {
		path += "?all=true"
		payload = map[string]any{}
	} else {
		payload = map[string]any{bodyKey: ids}
	}

	res, err := c.postJSON(ctx, path, payload, "")
	if err != nil {
		return err
	}
	return checkNotificationJSONError(res)
}

func checkNotificationStatus(status int) error {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return newSessionExpiredError()
	}
	if status >= 400 {
		return newRejectedError(fmt.Sprintf("上游通知接口返回 HTTP %d", status))
	}
	return nil
}

func checkNotificationJSONError(raw map[string]any) error {
	if raw == nil {
		return nil
	}
	ok, exists := raw["success"].(bool)
	if !exists || ok {
		return nil
	}
	msg := strings.TrimSpace(stringFromAny(raw["message"]))
	lower := strings.ToLower(msg)
	if strings.Contains(msg, "登录") || strings.Contains(lower, "login") ||
		strings.Contains(lower, "unauthorized") || strings.Contains(lower, "auth") {
		return newSessionExpiredError()
	}
	if msg == "" {
		msg = "获取站内通知失败"
	}
	return newRejectedError(msg)
}

func countLocalUnread(items []NotificationItem, kind string) NotificationCounts {
	localUnread := 0
	for _, it := range items {
		if !it.Read {
			localUnread++
		}
	}
	counts := NotificationCounts{Total: localUnread}
	switch kind {
	case "reply":
		counts.Reply = localUnread
	case "at":
		counts.At = localUnread
	case "message":
		counts.Message = localUnread
	}
	return counts
}
