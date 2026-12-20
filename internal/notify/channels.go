package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (s *Service) dispatch(ctx context.Context, cfg Config, event, title, body, linkURL string) error {
	var errs []string
	if s.browser != nil && s.browser.SubscribedCount(ctx) > 0 {
		if err := s.browser.Send(ctx, title, body, linkURL); err != nil {
			errs = append(errs, "WebPush: "+err.Error())
		}
	}
	if cfg.TGBotToken != "" && cfg.TGChatID != "" {
		if err := s.sendTelegram(ctx, cfg.TGBotToken, cfg.TGChatID, title, body, linkURL); err != nil {
			errs = append(errs, "Telegram: "+err.Error())
		}
	}
	if cfg.BarkURL != "" {
		if err := s.sendBark(ctx, cfg.BarkURL, title, body, linkURL); err != nil {
			errs = append(errs, "Bark: "+err.Error())
		}
	}
	if cfg.WebhookURL != "" {
		if err := s.sendWebhook(ctx, cfg.WebhookURL, cfg.WebhookSecret, event, title, body, linkURL); err != nil {
			errs = append(errs, "Webhook: "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func (s *Service) sendTelegram(ctx context.Context, token, chatID, title, body, linkURL string) error {
	text := title + "\n" + body
	if linkURL != "" {
		text += "\n" + linkURL
	}
	return s.postJSON(ctx, "https://api.telegram.org/bot"+token+"/sendMessage", map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": false,
	}, nil)
}

func (s *Service) sendBark(ctx context.Context, barkURL, title, body, linkURL string) error {
	payload := map[string]any{
		"title": title,
		"body":  body,
		"group": "NSRelay",
	}
	if linkURL != "" {
		payload["url"] = linkURL
	}
	return s.postJSON(ctx, barkURL, payload, nil)
}

func (s *Service) sendWebhook(ctx context.Context, target, secret, event, title, body, linkURL string) error {
	headers := map[string]string{}
	if secret != "" {
		headers["X-NSRelay-Secret"] = secret
	}
	return s.postJSON(ctx, target, map[string]any{
		"event":     event,
		"title":     title,
		"body":      body,
		"url":       linkURL,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, headers)
}

func (s *Service) postJSON(ctx context.Context, target string, payload any, extra map[string]string) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return errors.New("推送通道地址格式无效")
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return sanitizeTransportError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// sanitizeTransportError strips request URLs from *url.Error so bot tokens and Bark keys never leak.
func sanitizeTransportError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		return fmt.Errorf("连接推送服务端失败: %v", ue.Err)
	}
	return errors.New("推送请求发送失败")
}

func eventEnabled(cfg Config, event string) bool {
	switch event {
	case EventCheckin:
		return cfg.NotifyCheckin
	case EventCookieExpiry:
		return cfg.NotifyCookieExpiry
	case EventKeywordHit:
		return cfg.NotifyKeywords
	default:
		return true
	}
}
