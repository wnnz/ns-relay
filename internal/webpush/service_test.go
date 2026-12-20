package webpush

import (
	"context"
	"testing"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/vault"
)

func TestVAPIDPersistenceAndSubscriptionLifecycle(t *testing.T) {
	store := memory.New()
	cipher, _ := crypto.NewCipher("test-webpush-secret")
	svc := NewService(store, vault.NewService(store, cipher))

	st1, err := svc.Status(context.Background())
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}
	if st1.PublicKey == "" || st1.SubscribedCount != 0 {
		t.Fatalf("unexpected initial status: %+v", st1)
	}

	// Reload from fresh instance should reuse persisted VAPID keypair.
	svc2 := NewService(store, vault.NewService(store, cipher))
	st2, err := svc2.Status(context.Background())
	if err != nil || st2.PublicKey != st1.PublicKey {
		t.Fatalf("expected persisted VAPID public key %q, got %q (err=%v)", st1.PublicKey, st2.PublicKey, err)
	}

	var in SubscribeInput
	in.Endpoint = "https://fcm.googleapis.com/fcm/send/example-token"
	in.Keys.P256dh = "BExampleP256dhKey"
	in.Keys.Auth = "ExampleAuthSecret"
	st3, err := svc2.Subscribe(context.Background(), in, "Chrome")
	if err != nil || st3.SubscribedCount != 1 {
		t.Fatalf("Subscribe failed: %+v err=%v", st3, err)
	}

	st4, err := svc2.Unsubscribe(context.Background(), in.Endpoint)
	if err != nil || st4.SubscribedCount != 0 {
		t.Fatalf("Unsubscribe failed: %+v err=%v", st4, err)
	}
	if defaultVAPIDSubscriber[:8] != "https://" {
		t.Fatalf("defaultVAPIDSubscriber must start with https:// for Apple APNs compatibility, got %q", defaultVAPIDSubscriber)
	}
	svc2.SetSubscriber("https://custom.example.com/")
	if svc2.subscriber != "https://custom.example.com" {
		t.Fatalf("unexpected subscriber after SetSubscriber: %q", svc2.subscriber)
	}
}
