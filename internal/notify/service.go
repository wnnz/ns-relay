package notify

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/vault"
)

// Service dispatches alerts to configured Telegram, Bark, Webhook, and Web Push channels.
type Service struct {
	vault          *vault.Service
	httpClient     *http.Client
	browser        BrowserPusher
	mu             sync.RWMutex
	defaultBaseURL string
}

// NewService constructs a push notification Service.
func NewService(v *vault.Service) *Service {
	return &Service{
		vault:      v,
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

// SetDefaultBaseURL configures the fallback public URL used in outbound links.
func (s *Service) SetDefaultBaseURL(raw string) {
	if u := strings.TrimRight(strings.TrimSpace(raw), "/"); u != "" && !isPlaceholderBaseURL(u) {
		s.mu.Lock()
		s.defaultBaseURL = u
		s.mu.Unlock()
	}
}

// ObserveBaseURL learns the real site origin from an authenticated request and persists it if unset.
func (s *Service) ObserveBaseURL(ctx context.Context, raw string) {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if u == "" || isPlaceholderBaseURL(u) {
		return
	}
	s.mu.RLock()
	cur := s.defaultBaseURL
	s.mu.RUnlock()
	if cur == u || (cur != "" && !isLoopbackBaseURL(cur) && isLoopbackBaseURL(u)) {
		return
	}

	s.mu.Lock()
	if s.defaultBaseURL == u || (s.defaultBaseURL != "" && !isLoopbackBaseURL(s.defaultBaseURL) && isLoopbackBaseURL(u)) {
		s.mu.Unlock()
		return
	}
	s.defaultBaseURL = u
	s.mu.Unlock()

	if s.vault == nil || isLoopbackBaseURL(u) {
		return
	}
	var saved Config
	ok, _, err := s.vault.LoadJSON(ctx, vault.KeyPushConfig, &saved)
	if err != nil {
		return
	}
	if !ok {
		saved = Config{
			PublicBaseURL:      u,
			NotifyCheckin:      true,
			NotifyCookieExpiry: true,
			NotifyKeywords:     true,
		}
	} else if isPlaceholderBaseURL(saved.PublicBaseURL) {
		saved.PublicBaseURL = u
	} else {
		return
	}
	_ = s.vault.SaveJSON(ctx, vault.KeyPushConfig, saved, map[string]any{
		"updatedAt": time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Service) fallbackBaseURL() string {
	s.mu.RLock()
	u := s.defaultBaseURL
	s.mu.RUnlock()
	if isPlaceholderBaseURL(u) {
		return ""
	}
	return u
}

// SetBrowserPusher attaches the Web Push dispatcher for native browser notifications.
func (s *Service) SetBrowserPusher(b BrowserPusher) {
	s.browser = b
}

func (s *Service) load(ctx context.Context) (Config, error) {
	fallback := s.fallbackBaseURL()
	cfg := Config{
		PublicBaseURL:      fallback,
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
	if isPlaceholderBaseURL(saved.PublicBaseURL) {
		saved.PublicBaseURL = fallback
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
	if cfg.PublicBaseURL != "" {
		s.SetDefaultBaseURL(cfg.PublicBaseURL)
	}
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
	if err != nil || isPlaceholderBaseURL(cfg.PublicBaseURL) {
		return s.fallbackBaseURL()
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
