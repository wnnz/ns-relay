package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wnnz/ns-relay/internal/api"
	"github.com/wnnz/ns-relay/internal/auth"
	"github.com/wnnz/ns-relay/internal/checkin"
	"github.com/wnnz/ns-relay/internal/config"
	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/monitor"
	"github.com/wnnz/ns-relay/internal/nodeimage"
	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/notify"
	"github.com/wnnz/ns-relay/internal/storage"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/storage/postgres"
	"github.com/wnnz/ns-relay/internal/updater"
	"github.com/wnnz/ns-relay/internal/vault"
	"github.com/wnnz/ns-relay/internal/webpush"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := openStore(ctx, cfg)
	if err != nil {
		log.Fatalf("init storage: %v", err)
	}
	defer store.Close()

	cipher, err := crypto.NewCipher(cfg.SecretKey)
	if err != nil {
		log.Fatalf("init cipher: %v", err)
	}

	vaultSvc := vault.NewService(store, cipher)
	authSvc := auth.NewService(store)

	nsClient, err := nodeseek.NewClient(nodeseek.ClientOptions{
		BaseURL:      cfg.UpstreamBaseURL,
		RSSURL:       cfg.UpstreamRSSURL,
		ProxyURL:     cfg.UpstreamProxy,
		RateLimitRPS: cfg.RateLimitRPS,
		Vault:        vaultSvc,
	})
	if err != nil {
		log.Fatalf("init nodeseek client: %v", err)
	}
	imgClient := nodeimage.NewClient(cfg.NodeImageAPIBase, cfg.NodeImageAPIKey, vaultSvc)
	webPushSvc := webpush.NewService(store, vaultSvc)
	notifySvc := notify.NewService(vaultSvc)
	notifySvc.SetBrowserPusher(webPushSvc)
	if savedURL := notifySvc.PublicBaseURL(ctx); savedURL != "" {
		webPushSvc.SetSubscriber(savedURL)
	}
	checkinSvc := checkin.NewService(store, nsClient)
	checkinSvc.SetNotifier(notifySvc)
	monitorSvc := monitor.NewService(store, nsClient, notifySvc)
	updaterSvc := updater.NewService(updater.Options{
		Repo:          cfg.UpdateRepo,
		WebhookURL:    cfg.UpdateWebhookURL,
		WebhookSecret: cfg.UpdateWebhookSecret,
		Vault:         vaultSvc,
		Notifier:      notifySvc,
		OnRestart:     stop,
	})

	go checkinSvc.Start(ctx)
	go monitorSvc.Start(ctx)
	go updaterSvc.Start(ctx)

	router := api.NewRouter(api.Dependencies{
		Store:        store,
		Auth:         authSvc,
		NodeSeek:     nsClient,
		NodeImage:    imgClient,
		Checkin:      checkinSvc,
		Notify:       notifySvc,
		WebPush:      webPushSvc,
		Monitor:      monitorSvc,
		Updater:      updaterSvc,
		CookieSecure: cfg.CookieSecure,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("NSRelay listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("NSRelay shutdown complete")
}

func openStore(ctx context.Context, cfg config.Config) (storage.Store, error) {
	if cfg.DevInMemoryStore {
		log.Println("WARNING: running with DEV_IN_MEMORY_STORE=true (ephemeral memory store)")
		return memory.New(), nil
	}
	return postgres.Open(ctx, cfg.DatabaseURL)
}

func runHealthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/api/v1/health")
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
