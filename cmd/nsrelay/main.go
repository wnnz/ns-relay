package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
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
	"github.com/wnnz/ns-relay/internal/storage/sqlite"
	"github.com/wnnz/ns-relay/internal/sysproxy"
	"github.com/wnnz/ns-relay/internal/updater"
	"github.com/wnnz/ns-relay/internal/vault"
	"github.com/wnnz/ns-relay/internal/webpush"
)

type runtimeServices struct {
	deps    api.Dependencies
	checkin *checkin.Service
	monitor *monitor.Service
	updater *updater.Service
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}
	if maybeDetachBackground() {
		return
	}

	cfg, err := config.Load()
	if err != nil {
		log.Printf("load config: %v", err)
		pauseOnFatalIfDesktop(true)
		os.Exit(1)
	}
	configureProxies(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := openStore(ctx, cfg)
	if err != nil {
		fatalStartup(cfg.AutoLocalMode, "init storage (%s): %v", cfg.StorageDriver, err)
	}
	defer store.Close()

	rt := buildRuntime(ctx, cfg, store, stop)
	var bgWG sync.WaitGroup
	startBackgroundWorkers(ctx, &bgWG, rt)

	srv, ln := startHTTPServer(ctx, cfg, api.NewRouter(rt.deps))
	<-ctx.Done()
	gracefulShutdown(srv, ln, &bgWG, rt.updater)
}

func configureProxies(cfg config.Config) {
	if err := sysproxy.InstallDefault(cfg.UpstreamProxy); err != nil {
		fatalStartup(cfg.AutoLocalMode, "configure proxy: %v", err)
	}
	if err := nodeimage.ConfigureProxy(cfg.UpstreamProxy); err != nil {
		fatalStartup(cfg.AutoLocalMode, "configure image proxy: %v", err)
	}
}

func buildRuntime(ctx context.Context, cfg config.Config, store storage.Store, onRestart func()) runtimeServices {
	cipher, err := crypto.NewCipher(cfg.SecretKey)
	if err != nil {
		fatalStartup(cfg.AutoLocalMode, "init cipher: %v", err)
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
		fatalStartup(cfg.AutoLocalMode, "init nodeseek client: %v", err)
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
	monitorSvc.SetVault(vaultSvc)
	updaterSvc := updater.NewService(updater.Options{
		Repo:          cfg.UpdateRepo,
		WebhookURL:    cfg.UpdateWebhookURL,
		WebhookSecret: cfg.UpdateWebhookSecret,
		Vault:         vaultSvc,
		Notifier:      notifySvc,
		OnRestart:     onRestart,
	})

	return runtimeServices{
		checkin: checkinSvc,
		monitor: monitorSvc,
		updater: updaterSvc,
		deps: api.Dependencies{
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
		},
	}
}

func startBackgroundWorkers(ctx context.Context, wg *sync.WaitGroup, rt runtimeServices) {
	launch := func(fn func(context.Context)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn(ctx)
		}()
	}
	launch(rt.checkin.Start)
	launch(rt.monitor.Start)
	launch(rt.updater.Start)
}

func startHTTPServer(ctx context.Context, cfg config.Config, handler http.Handler) (*http.Server, net.Listener) {
	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		fatalStartup(cfg.AutoLocalMode, "端口 :%s 启动失败（可能已被占用，可在同目录 .env 中设置 PORT=18080）: %v", cfg.Port, err)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		localURL := "http://127.0.0.1:" + cfg.Port
		log.Printf("NSRelay listening on :%s (%s) [storage=%s proxy=%s]", cfg.Port, localURL, cfg.StorageDriver, sysproxy.DescribeActive(cfg.UpstreamProxy))
		if cfg.StorageDriver == "sqlite" {
			log.Printf("SQLite database: %s", cfg.SQLitePath)
		}
		if cfg.AutoSecretKeyPath != "" {
			log.Printf("Secret key file: %s", cfg.AutoSecretKeyPath)
		}
		if cfg.OpenBrowser {
			go openBrowserAfterDelay(ctx, localURL)
		}
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatalStartup(cfg.AutoLocalMode, "http server error: %v", err)
		}
	}()
	return srv, ln
}

func openBrowserAfterDelay(ctx context.Context, localURL string) {
	timer := time.NewTimer(350 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
		openLocalBrowser(localURL)
	}
}

func gracefulShutdown(srv *http.Server, _ net.Listener, bgWG *sync.WaitGroup, updaterSvc *updater.Service) {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http server shutdown error: %v", err)
	}
	waitWorkers(bgWG, 5*time.Second)
	relaunchUpdatedBinaryIfDesktop(updaterSvc.PendingRelaunchTarget())
	log.Println("NSRelay shutdown complete")
}

func waitWorkers(wg *sync.WaitGroup, timeout time.Duration) {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		log.Printf("background workers did not stop within %s; proceeding with shutdown", timeout)
	}
}

func fatalStartup(autoLocal bool, format string, args ...any) {
	log.Printf(format, args...)
	pauseOnFatalIfDesktop(autoLocal)
	os.Exit(1)
}

func openStore(ctx context.Context, cfg config.Config) (storage.Store, error) {
	switch cfg.StorageDriver {
	case "memory":
		log.Println("WARNING: running with DEV_IN_MEMORY_STORE=true (ephemeral memory store)")
		return memory.New(), nil
	case "sqlite":
		return sqlite.Open(ctx, cfg.SQLitePath)
	default:
		return postgres.Open(ctx, cfg.DatabaseURL)
	}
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
