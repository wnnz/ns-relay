package updater

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/notify"
	"github.com/wnnz/ns-relay/internal/vault"
	"github.com/wnnz/ns-relay/internal/version"
)

// Options configures the GitHub Release updater service.
type Options struct {
	Repo           string
	APIBase        string
	WebhookURL     string
	WebhookSecret  string
	Vault          *vault.Service
	Notifier       *notify.Service
	CurrentVersion string
	TargetPath     string
	ModeOverride   string
	OnRestart      func()
}

// Service checks GitHub Releases, sends new-version alerts, and applies updates.
type Service struct {
	repo          string
	apiBase       string
	webhookURL    string
	webhookSecret string
	vault         *vault.Service
	notifier      *notify.Service
	currentVer    string
	targetPath    string
	modeOverride  string
	onRestart     func()
	httpClient    *http.Client
	dlClient      *http.Client

	mu             sync.Mutex
	latest         *ReleaseInfo
	checkedAt      time.Time
	lastErr        string
	applying       bool
	lastAutoTag    string
	relaunchTarget string
	restartTimer   *time.Timer
}

// NewService creates an updater Service.
func NewService(opts Options) *Service {
	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = "wnnz/ns-relay"
	}
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBase), "/")
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}
	return &Service{
		repo:          repo,
		apiBase:       apiBase,
		webhookURL:    strings.TrimSpace(opts.WebhookURL),
		webhookSecret: strings.TrimSpace(opts.WebhookSecret),
		vault:         opts.Vault,
		notifier:      opts.Notifier,
		currentVer:    strings.TrimSpace(opts.CurrentVersion),
		targetPath:    strings.TrimSpace(opts.TargetPath),
		modeOverride:  strings.TrimSpace(opts.ModeOverride),
		onRestart:     opts.OnRestart,
		httpClient:    &http.Client{Timeout: 20 * time.Second},
		dlClient:      &http.Client{Timeout: 5 * time.Minute},
	}
}

// Start runs periodic release checks until ctx is cancelled.
func (s *Service) Start(ctx context.Context) {
	defer s.cancelRestartTimer()
	initial := time.NewTimer(25 * time.Second)
	defer initial.Stop()
	select {
	case <-ctx.Done():
		return
	case <-initial.C:
		s.scheduledTick(ctx)
	}

	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scheduledTick(ctx)
		}
	}
}

func (s *Service) scheduledTick(ctx context.Context) {
	cfg := s.loadConfig(ctx)
	if !cfg.Enabled {
		return
	}
	s.mu.Lock()
	due := s.checkedAt.IsZero() || time.Since(s.checkedAt) >= time.Duration(cfg.IntervalHours)*time.Hour
	s.mu.Unlock()
	if !due {
		return
	}
	if _, err := s.CheckNow(ctx, true); err != nil {
		log.Printf("[updater] check failed: %v", err)
	}
}

// Status returns the current cached update status without forcing a network call.
func (s *Service) Status(ctx context.Context) Status {
	cfg := s.loadConfig(ctx)
	cur := s.currentInfo()
	mode := s.detectMode()

	s.mu.Lock()
	defer s.mu.Unlock()

	var latestCopy *ReleaseInfo
	avail := false
	if s.latest != nil {
		cp := *s.latest
		latestCopy = &cp
		avail = IsNewer(cur.Version, cp.Tag)
	}
	return Status{
		Current:         cur,
		Repo:            s.repo,
		Mode:            mode,
		CanSelfApply:    mode == ModeBinary || mode == ModeWebhook,
		UpdateAvailable: avail,
		Latest:          latestCopy,
		CheckedAt:       formatTime(s.checkedAt),
		LastError:       s.lastErr,
		Config:          cfg,
	}
}

// UpdateConfig persists updater preferences to the vault.
func (s *Service) UpdateConfig(ctx context.Context, next Config) (Status, error) {
	prev := s.loadConfig(ctx)
	next.LastNotifiedTag = prev.LastNotifiedTag
	next = normalizeConfig(next)
	if s.vault != nil {
		meta := map[string]any{"updatedAt": time.Now().UTC().Format(time.RFC3339)}
		if err := s.vault.SaveJSON(ctx, vault.KeyUpdateConfig, next, meta); err != nil {
			return Status{}, err
		}
	}
	return s.Status(ctx), nil
}

// CheckNow queries GitHub Releases (respecting a 5-min cache unless force is true).
func (s *Service) CheckNow(ctx context.Context, force bool) (Status, error) {
	return s.refreshLatest(ctx, force, true)
}

func (s *Service) refreshLatest(ctx context.Context, force bool, allowSideEffects bool) (Status, error) {
	s.mu.Lock()
	if !force && !s.checkedAt.IsZero() && time.Since(s.checkedAt) < 5*time.Minute {
		s.mu.Unlock()
		return s.Status(ctx), nil
	}
	s.mu.Unlock()

	rel, err := s.fetchLatestRelease(ctx)
	s.mu.Lock()
	s.checkedAt = time.Now().UTC()
	if err != nil {
		s.lastErr = err.Error()
		s.mu.Unlock()
		return s.Status(ctx), err
	}
	s.lastErr = ""
	s.latest = rel
	s.mu.Unlock()

	st := s.Status(ctx)
	if allowSideEffects && st.UpdateAvailable && rel != nil {
		s.handleNewRelease(ctx, st.Config, *rel, st.Mode)
		return s.Status(ctx), nil
	}
	return st, nil
}

func (s *Service) handleNewRelease(ctx context.Context, cfg Config, rel ReleaseInfo, mode string) {
	if cfg.NotifyNewRelease && s.notifier != nil && cfg.LastNotifiedTag != rel.Tag {
		title := fmt.Sprintf("NSRelay 发现新版本 %s", rel.Tag)
		body := fmt.Sprintf("当前版本：%s -> 最新版本：%s", s.currentInfo().Version, rel.Tag)
		if err := s.notifier.Send(ctx, notify.EventUpdate, title, body, rel.HTMLURL); err != nil {
			log.Printf("[updater] notify %s failed: %v", rel.Tag, err)
		}
		cfg.LastNotifiedTag = rel.Tag
		if s.vault != nil {
			if err := s.vault.SaveJSON(ctx, vault.KeyUpdateConfig, cfg, map[string]any{
				"updatedAt": time.Now().UTC().Format(time.RFC3339),
			}); err != nil {
				log.Printf("[updater] save notified tag failed: %v", err)
			}
		}
	}

	_, curIsSemver := ParseSemver(s.currentInfo().Version)
	if cfg.AutoApply && curIsSemver && (mode == ModeBinary || mode == ModeWebhook) {
		s.mu.Lock()
		alreadyTried := s.lastAutoTag == rel.Tag
		if !alreadyTried {
			s.lastAutoTag = rel.Tag
		}
		s.mu.Unlock()
		if !alreadyTried {
			if _, err := s.ApplyNow(ctx); err != nil {
				log.Printf("[updater] auto-apply %s failed: %v", rel.Tag, err)
			}
		}
	}
}

func (s *Service) loadConfig(ctx context.Context) Config {
	cfg := defaultConfig()
	if s.vault == nil {
		return cfg
	}
	var stored Config
	if ok, _, err := s.vault.LoadJSON(ctx, vault.KeyUpdateConfig, &stored); err == nil && ok {
		return normalizeConfig(stored)
	}
	return cfg
}

func (s *Service) currentInfo() version.Info {
	info := version.Current()
	if s.currentVer != "" {
		info.Version = s.currentVer
	}
	return info
}

// PendingRelaunchTarget returns the updated binary path when a self-update succeeded and expects relaunch.
func (s *Service) PendingRelaunchTarget() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.relaunchTarget
}

func (s *Service) cancelRestartTimer() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.restartTimer != nil {
		s.restartTimer.Stop()
		s.restartTimer = nil
	}
}
