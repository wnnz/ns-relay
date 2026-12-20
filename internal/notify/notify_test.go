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
		PublicBaseURL:      "https://nsrelay.example.com",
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
	if !view.BarkConfigured || !view.WebhookConfigured {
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
