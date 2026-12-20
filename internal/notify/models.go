package notify

import (
	"context"
	"strings"
)

const placeholderBaseURL = "https://nsrelay.example.com"

const (
	EventCheckin      = "checkin"
	EventCookieExpiry = "cookie_expiry"
	EventKeywordHit   = "keyword_hit"
	EventUpdate       = "update"
	EventTest         = "test"
)

// Config holds encrypted push channel credentials and notification toggles.
type Config struct {
	PublicBaseURL      string `json:"publicBaseUrl"`
	NotifyCheckin      bool   `json:"notifyCheckin"`
	NotifyCookieExpiry bool   `json:"notifyCookieExpiry"`
	NotifyKeywords     bool   `json:"notifyKeywords"`
	TGBotToken         string `json:"tgBotToken"`
	TGChatID           string `json:"tgChatId"`
	BarkURL            string `json:"barkUrl"`
	WebhookURL         string `json:"webhookUrl"`
	WebhookSecret      string `json:"webhookSecret"`
}

// PublicView exposes non-sensitive push configuration state to the UI.
type PublicView struct {
	PublicBaseURL      string `json:"publicBaseUrl"`
	NotifyCheckin      bool   `json:"notifyCheckin"`
	NotifyCookieExpiry bool   `json:"notifyCookieExpiry"`
	NotifyKeywords     bool   `json:"notifyKeywords"`
	TGConfigured       bool   `json:"tgConfigured"`
	TGChatID           string `json:"tgChatId"`
	BarkConfigured     bool   `json:"barkConfigured"`
	WebhookConfigured  bool   `json:"webhookConfigured"`
	WebPushCount       int    `json:"webPushCount"`
}

// BrowserPusher sends W3C Web Push messages to subscribed browsers.
type BrowserPusher interface {
	Send(ctx context.Context, title, body, linkURL string) error
	SubscribedCount(ctx context.Context) int
}

// UpdateInput updates toggles and optionally replaces secret tokens when non-empty.
type UpdateInput struct {
	PublicBaseURL      string `json:"publicBaseUrl"`
	NotifyCheckin      bool   `json:"notifyCheckin"`
	NotifyCookieExpiry bool   `json:"notifyCookieExpiry"`
	NotifyKeywords     bool   `json:"notifyKeywords"`
	TGBotToken         string `json:"tgBotToken"`
	TGChatID           string `json:"tgChatId"`
	ClearTG            bool   `json:"clearTg"`
	BarkURL            string `json:"barkUrl"`
	ClearBark          bool   `json:"clearBark"`
	WebhookURL         string `json:"webhookUrl"`
	WebhookSecret      string `json:"webhookSecret"`
	ClearWebhook       bool   `json:"clearWebhook"`
}

func isPlaceholderBaseURL(u string) bool {
	trimmed := strings.TrimRight(strings.TrimSpace(u), "/")
	return trimmed == "" || strings.EqualFold(trimmed, placeholderBaseURL)
}

func isLoopbackBaseURL(u string) bool {
	lower := strings.ToLower(u)
	return strings.Contains(lower, "://localhost") || strings.Contains(lower, "://127.0.0.1") || strings.Contains(lower, "://[::1]")
}

func applyUpdateInput(cfg *Config, in UpdateInput) {
	if base := strings.TrimRight(strings.TrimSpace(in.PublicBaseURL), "/"); base != "" && !isPlaceholderBaseURL(base) {
		cfg.PublicBaseURL = base
	}
	cfg.NotifyCheckin = in.NotifyCheckin
	cfg.NotifyCookieExpiry = in.NotifyCookieExpiry
	cfg.NotifyKeywords = in.NotifyKeywords

	if in.ClearTG {
		cfg.TGBotToken, cfg.TGChatID = "", ""
	} else {
		if t := strings.TrimSpace(in.TGBotToken); t != "" {
			cfg.TGBotToken = t
		}
		if c := strings.TrimSpace(in.TGChatID); c != "" {
			cfg.TGChatID = c
		}
	}
	if in.ClearBark {
		cfg.BarkURL = ""
	} else if b := strings.TrimSpace(in.BarkURL); b != "" {
		cfg.BarkURL = strings.TrimRight(b, "/")
	}
	if in.ClearWebhook {
		cfg.WebhookURL, cfg.WebhookSecret = "", ""
	} else {
		if w := strings.TrimSpace(in.WebhookURL); w != "" {
			cfg.WebhookURL = w
		}
		if sec := strings.TrimSpace(in.WebhookSecret); sec != "" {
			cfg.WebhookSecret = sec
		}
	}
}
