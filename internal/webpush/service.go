package webpush

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	wp "github.com/SherClockHolmes/webpush-go"

	"github.com/wnnz/ns-relay/internal/storage"
	"github.com/wnnz/ns-relay/internal/vault"
)

const defaultVAPIDSubscriber = "https://nsrelay.example.com"

type vapidKeys struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey string `json:"privateKey"`
}

// SubscribeInput carries browser PushSubscription fields sent from the client.
type SubscribeInput struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// StatusView reports VAPID public key and total subscribed browser count.
type StatusView struct {
	PublicKey       string `json:"publicKey"`
	SubscribedCount int    `json:"subscribedCount"`
}

// Service manages VAPID keys, browser subscriptions, and W3C Web Push delivery.
type Service struct {
	repo       storage.WebPushRepo
	vault      *vault.Service
	subscriber string
	mu         sync.Mutex
	keys       *vapidKeys
}

// NewService constructs a Web Push Service.
func NewService(repo storage.WebPushRepo, v *vault.Service) *Service {
	return &Service{repo: repo, vault: v, subscriber: defaultVAPIDSubscriber}
}

// SetSubscriber configures the https:// VAPID subject URL (required by Apple APNs).
func (s *Service) SetSubscriber(raw string) {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasPrefix(u, "https://") && !strings.Contains(strings.ToLower(u), "nsrelay.example.com") {
		s.mu.Lock()
		s.subscriber = u
		s.mu.Unlock()
	}
}

func (s *Service) currentSubscriber() string {
	s.mu.Lock()
	sub := s.subscriber
	s.mu.Unlock()
	if sub == "" {
		return defaultVAPIDSubscriber
	}
	return sub
}

// Status returns the VAPID public key (auto-generated on first access) and device count.
func (s *Service) Status(ctx context.Context) (StatusView, error) {
	keys, err := s.ensureVAPID(ctx)
	if err != nil {
		return StatusView{}, err
	}
	subs, err := s.repo.ListWebPushSubs(ctx)
	if err != nil {
		return StatusView{}, err
	}
	return StatusView{
		PublicKey:       keys.PublicKey,
		SubscribedCount: len(subs),
	}, nil
}

// SubscribedCount returns how many browser endpoints are currently subscribed.
func (s *Service) SubscribedCount(ctx context.Context) int {
	subs, err := s.repo.ListWebPushSubs(ctx)
	if err != nil {
		return 0
	}
	return len(subs)
}

// Subscribe validates and persists a browser PushSubscription.
func (s *Service) Subscribe(ctx context.Context, in SubscribeInput, userAgent string) (StatusView, error) {
	ep := strings.TrimSpace(in.Endpoint)
	p256 := strings.TrimSpace(in.Keys.P256dh)
	auth := strings.TrimSpace(in.Keys.Auth)
	if !strings.HasPrefix(ep, "https://") || p256 == "" || auth == "" {
		return StatusView{}, errors.New("无效的浏览器推送订阅信息")
	}
	if err := s.repo.UpsertWebPushSub(ctx, storage.WebPushSubscription{
		Endpoint:  ep,
		P256dh:    p256,
		AuthKey:   auth,
		UserAgent: userAgent,
	}); err != nil {
		return StatusView{}, err
	}
	return s.Status(ctx)
}

// Unsubscribe removes a browser endpoint subscription.
func (s *Service) Unsubscribe(ctx context.Context, endpoint string) (StatusView, error) {
	if ep := strings.TrimSpace(endpoint); ep != "" {
		if err := s.repo.DeleteWebPushSub(ctx, ep); err != nil {
			return StatusView{}, err
		}
	}
	return s.Status(ctx)
}

// Send delivers a native browser notification payload to all subscribed devices.
func (s *Service) Send(ctx context.Context, title, body, linkURL string) error {
	subs, err := s.repo.ListWebPushSubs(ctx)
	if err != nil || len(subs) == 0 {
		return err
	}
	keys, err := s.ensureVAPID(ctx)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{
		"title": title,
		"body":  body,
		"url":   linkURL,
		"icon":  "/icon.svg",
	})
	if err != nil {
		return err
	}

	var errs []string
	for _, sub := range subs {
		host := endpointHost(sub.Endpoint)
		resp, sendErr := wp.SendNotification(payload, &wp.Subscription{
			Endpoint: sub.Endpoint,
			Keys: wp.Keys{
				P256dh: sub.P256dh,
				Auth:   sub.AuthKey,
			},
		}, &wp.Options{
			Subscriber:      s.currentSubscriber(),
			VAPIDPublicKey:  keys.PublicKey,
			VAPIDPrivateKey: keys.PrivateKey,
			Urgency:         wp.UrgencyHigh,
			TTL:             3600,
			HTTPClient:      &http.Client{Timeout: 12 * time.Second},
		})
		if sendErr != nil {
			log.Printf("webpush send error (%s): %v", host, sendErr)
			errs = append(errs, fmt.Sprintf("%s: %v", host, sendErr))
			continue
		}
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			log.Printf("webpush pruning expired subscription (%s): HTTP %d", host, resp.StatusCode)
			_ = s.repo.DeleteWebPushSub(ctx, sub.Endpoint)
			continue
		}
		if resp.StatusCode >= 400 {
			detail := strings.TrimSpace(string(respBody))
			log.Printf("webpush rejected (%s): HTTP %d %s", host, resp.StatusCode, detail)
			errs = append(errs, fmt.Sprintf("%s: HTTP %d %s", host, resp.StatusCode, detail))
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func endpointHost(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return "push-endpoint"
}

func (s *Service) ensureVAPID(ctx context.Context) (vapidKeys, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys != nil {
		return *s.keys, nil
	}
	if s.vault != nil {
		var saved vapidKeys
		ok, _, err := s.vault.LoadJSON(ctx, vault.KeyWebPushVAPID, &saved)
		if err != nil {
			return vapidKeys{}, err
		}
		if ok && saved.PublicKey != "" && saved.PrivateKey != "" {
			s.keys = &saved
			return saved, nil
		}
	}
	priv, pub, err := wp.GenerateVAPIDKeys()
	if err != nil {
		return vapidKeys{}, err
	}
	generated := vapidKeys{PublicKey: pub, PrivateKey: priv}
	if s.vault != nil {
		if err := s.vault.SaveJSON(ctx, vault.KeyWebPushVAPID, generated, map[string]any{
			"createdAt": time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			return vapidKeys{}, err
		}
	}
	s.keys = &generated
	return generated, nil
}
