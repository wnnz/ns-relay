package notify

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/wnnz/ns-relay/internal/vault"
)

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

// Service dispatches alerts to configured Telegram, Bark, Webhook, and Web Push channels.
type Service struct {
	vault          *vault.Service
	httpClient     *http.Client
	browser        BrowserPusher
	defaultBaseURL string
}

// NewService constructs a push notification Service.
func NewService(v *vault.Service) *Service {
	return &Service{
		vault:          v,
		httpClient:     &http.Client{Timeout: 12 * time.Second},
		defaultBaseURL: "https://nsrelay.example.com",
	}
}

// SetDefaultBaseURL configures the fallback public URL used in outbound links.
func (s *Service) SetDefaultBaseURL(raw string) {
	if u := strings.TrimRight(strings.TrimSpace(raw), "/"); u != "" {
		s.defaultBaseURL = u
	}
}

// SetBrowserPusher attaches the Web Push dispatcher for native browser notifications.
func (s *Service) SetBrowserPusher(b BrowserPusher) {
	s.browser = b
}

func (s *Service) load(ctx context.Context) (Config, error) {
	cfg := Config{
		PublicBaseURL:      s.defaultBaseURL,
		NotifyCheckin:      true,
		NotifyCookieExpiry: true,
		NotifyKeywords:     true,
	}
	if s.vault == nil {
		return cfg, nil
	}
	var saved Config
	ok, _, err := s.vault.LoadJSON(ctx, vault.KeyPushConfig, &saved)
	if err != nil || !ok {
		return cfg, err
	}
	if saved.PublicBaseURL == "" {
		saved.PublicBaseURL = cfg.PublicBaseURL
	}
	return saved, nil
}

// View returns the sanitized push configuration for UI display.
func (s *Service) View(ctx context.Context) (PublicView, error) {
	cfg, err := s.load(ctx)
	if err != nil {
		return PublicView{}, err
	}
	return s.toPublicView(ctx, cfg), nil
}

// Update merges and encrypts updated push settings.
func (s *Service) Update(ctx context.Context, in UpdateInput) (PublicView, error) {
	cfg, err := s.load(ctx)
	if err != nil {
		return PublicView{}, err
	}
	applyUpdateInput(&cfg, in)
	if s.vault != nil {
		meta := map[string]any{"updatedAt": time.Now().UTC().Format(time.RFC3339)}
		if err := s.vault.SaveJSON(ctx, vault.KeyPushConfig, cfg, meta); err != nil {
			return PublicView{}, err
		}
	}
	return s.toPublicView(ctx, cfg), nil
}

// PublicBaseURL returns the configured external URL for linking to posts in alerts.
func (s *Service) PublicBaseURL(ctx context.Context) string {
	cfg, err := s.load(ctx)
	if err != nil || cfg.PublicBaseURL == "" {
		return s.defaultBaseURL
	}
	return cfg.PublicBaseURL
}

// Send dispatches an alert to all configured channels if the event toggle is enabled.
func (s *Service) Send(ctx context.Context, event, title, body, linkURL string) error {
	cfg, err := s.load(ctx)
	if err != nil {
		return err
	}
	if !eventEnabled(cfg, event) {
		return nil
	}
	return s.dispatch(ctx, cfg, event, title, body, linkURL)
}

// SendTest sends a verification message across all currently configured channels.
func (s *Service) SendTest(ctx context.Context) error {
	cfg, err := s.load(ctx)
	if err != nil {
		return err
	}
	browserCount := 0
	if s.browser != nil {
		browserCount = s.browser.SubscribedCount(ctx)
	}
	if cfg.TGBotToken == "" && cfg.BarkURL == "" && cfg.WebhookURL == "" && browserCount == 0 {
		return errors.New("请先开启本机浏览器推送，或配置 Telegram / Bark / Webhook 中的至少一个通道")
	}
	return s.dispatch(ctx, cfg, EventTest, "NSRelay 推送通道测试", "你的 NSRelay 推送通知已成功连通！", cfg.PublicBaseURL)
}

func applyUpdateInput(cfg *Config, in UpdateInput) {
	if base := strings.TrimRight(strings.TrimSpace(in.PublicBaseURL), "/"); base != "" {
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

func (s *Service) toPublicView(ctx context.Context, cfg Config) PublicView {
	count := 0
	if s.browser != nil {
		count = s.browser.SubscribedCount(ctx)
	}
	return PublicView{
		PublicBaseURL:      cfg.PublicBaseURL,
		NotifyCheckin:      cfg.NotifyCheckin,
		NotifyCookieExpiry: cfg.NotifyCookieExpiry,
		NotifyKeywords:     cfg.NotifyKeywords,
		TGConfigured:       cfg.TGBotToken != "" && cfg.TGChatID != "",
		TGChatID:           cfg.TGChatID,
		BarkConfigured:     cfg.BarkURL != "",
		WebhookConfigured:  cfg.WebhookURL != "",
		WebPushCount:       count,
	}
}
