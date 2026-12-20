package notify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/vault"
)

func TestSendWebhookAndBark(t *testing.T) {
	var received []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		received = append(received, body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	store := memory.New()
	cipher, _ := crypto.NewCipher("test-push-secret")
	svc := NewService(vault.NewService(store, cipher))

	view, err := svc.Update(context.Background(), UpdateInput{
		PublicBaseURL:      "https://ns.demo.test",
		NotifyCheckin:      true,
		NotifyCookieExpiry: true,
		NotifyKeywords:     true,
		BarkURL:            srv.URL + "/bark",
		WebhookURL:         srv.URL + "/hook",
		WebhookSecret:      "sec123",
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !view.BarkConfigured || !view.WebhookConfigured || view.PublicBaseURL != "https://ns.demo.test" {
		t.Fatalf("expected bark & webhook configured, got %+v", view)
	}

	if err := svc.SendTest(context.Background()); err != nil {
		t.Fatalf("SendTest failed: %v", err)
	}
	if len(received) != 2 {
		t.Fatalf("expected 2 webhook/bark deliveries, got %d", len(received))
	}

	urlErr := &url.Error{
		Op:  "Post",
		URL: "https://api.telegram.org/bot123456:SUPER_SECRET_TOKEN/sendMessage",
		Err: errors.New("i/o timeout"),
	}
	sanitized := sanitizeTransportError(urlErr)
	if strings.Contains(sanitized.Error(), "SUPER_SECRET_TOKEN") {
		t.Fatalf("transport error leaked bot token: %v", sanitized)
	}
}

func TestObserveBaseURLAutoLearnsAndReplacesPlaceholder(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	cipher, _ := crypto.NewCipher("test-origin-secret")
	v := vault.NewService(store, cipher)

	// Simulate legacy vault record containing the old example placeholder.
	_ = v.SaveJSON(ctx, vault.KeyPushConfig, Config{
		PublicBaseURL:      "https://nsrelay.example.com",
		NotifyCheckin:      true,
		NotifyCookieExpiry: true,
		NotifyKeywords:     true,
	}, nil)

	svc := NewService(v)
	if got := svc.PublicBaseURL(ctx); got != "" {
		t.Fatalf("expected empty URL for legacy placeholder, got %q", got)
	}

	svc.ObserveBaseURL(ctx, "https://nsrelay.example.com")
	if got := svc.PublicBaseURL(ctx); got != "" {
		t.Fatalf("placeholder must never be learned, got %q", got)
	}

	svc.ObserveBaseURL(ctx, "https://ns.example.org/")
	if got := svc.PublicBaseURL(ctx); got != "https://ns.example.org" {
		t.Fatalf("expected learned real origin, got %q", got)
	}

	// Loopback requests must not overwrite an already-learned real domain.
	svc.ObserveBaseURL(ctx, "http://127.0.0.1:8080")
	if got := svc.PublicBaseURL(ctx); got != "https://ns.example.org" {
		t.Fatalf("loopback must not overwrite real origin, got %q", got)
	}

	// Fresh service instance must recover the persisted real origin from vault.
	restarted := NewService(v)
	if got := restarted.PublicBaseURL(ctx); got != "https://ns.example.org" {
		t.Fatalf("expected persisted real origin across restart, got %q", got)
	}
}
